package handlers

import (
	"book_management/config"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// GetAllGenreIDs - GET /api/genres/ids
func GetAllGenreIDs(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var whereSQL string
	var args []interface{}

	if q != "" {
		whereSQL = "WHERE name LIKE ?"
		args = append(args, "%"+q+"%")
	}

	rows, err := config.DB.Query(fmt.Sprintf("SELECT id FROM genres %s ORDER BY id", whereSQL), args...)
	if err != nil {
		jsonError(w, "Failed to fetch genre IDs", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}

	if ids == nil {
		ids = []int64{}
	}
	jsonResponse(w, map[string][]int64{"ids": ids}, http.StatusOK)
}

// GetGenres - GET /api/genres
func GetGenres(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	q := strings.TrimSpace(query.Get("q"))
	sort := query.Get("sort")
	dir := strings.ToUpper(query.Get("dir"))

	allowedSorts := map[string]bool{
		"id": true, "name": true, "created_at": true,
	}
	if !allowedSorts[sort] {
		sort = "id"
	}
	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}

	var whereClauses []string
	var args []interface{}

	if q != "" {
		whereClauses = append(whereClauses, "(name LIKE ?)")
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM genres %s", whereSQL)
	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count genres: "+err.Error(), http.StatusInternalServerError)
		return
	}

	offset := (page - 1) * perPage
	dataSQL := fmt.Sprintf("SELECT * FROM genres %s ORDER BY %s %s LIMIT ? OFFSET ?",
		whereSQL, sort, dir)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch genres: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var genres []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			switch v := val.(type) {
			case []byte:
				row[col] = string(v)
			case nil:
				row[col] = nil
			default:
				row[col] = v
			}
		}
		genres = append(genres, row)
	}

	if genres == nil {
		genres = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": genres,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// GetGenre - GET /api/genre?id=xxx
func GetGenre(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid genre ID", http.StatusBadRequest)
		return
	}

	rows, err := config.DB.Query("SELECT * FROM genres WHERE id = ? LIMIT 1", id)
	if err != nil {
		jsonError(w, "Failed to fetch genre: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()

	if rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			jsonError(w, "Failed to scan genre", http.StatusInternalServerError)
			return
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			switch v := val.(type) {
			case []byte:
				row[col] = string(v)
			case nil:
				row[col] = nil
			default:
				row[col] = v
			}
		}
		jsonResponse(w, row, http.StatusOK)
	} else {
		jsonError(w, "Genre not found", http.StatusNotFound)
	}
}

// CreateGenre - POST /api/genres
func CreateGenre(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	name, ok := input["name"].(string)
	if !ok || name == "" {
		jsonError(w, "Name is required", http.StatusUnprocessableEntity)
		return
	}

	var columns []string
	var placeholders []string
	var args []interface{}

	allowedFields := []string{"name", "description"}

	for _, field := range allowedFields {
		if val, exists := input[field]; exists {
			if val == nil || val == "" {
				continue
			}
			columns = append(columns, field)
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	}

	if len(columns) == 0 {
		jsonError(w, "No valid fields provided", http.StatusUnprocessableEntity)
		return
	}

	sql := fmt.Sprintf("INSERT INTO genres (%s) VALUES (%s)",
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := config.DB.Exec(sql, args...)
	if err != nil {
		jsonError(w, "Failed to create genre: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	jsonResponse(w, map[string]interface{}{"id": id, "message": "Genre created successfully"}, http.StatusCreated)
}

// UpdateGenre - PUT /api/genres
func UpdateGenre(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	idVal, ok := input["id"]
	if !ok {
		jsonError(w, "ID is required", http.StatusUnprocessableEntity)
		return
	}

	var id int64
	switch v := idVal.(type) {
	case float64:
		id = int64(v)
	case int:
		id = int64(v)
	case int64:
		id = v
	default:
		jsonError(w, "Invalid ID format", http.StatusUnprocessableEntity)
		return
	}

	delete(input, "id")

	if len(input) == 0 {
		jsonError(w, "No fields to update", http.StatusUnprocessableEntity)
		return
	}

	// Check if genre exists
	var exists int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM genres WHERE id = ?", id).Scan(&exists)
	if err != nil || exists == 0 {
		jsonError(w, "Genre not found", http.StatusNotFound)
		return
	}

	allowedFields := map[string]bool{
		"name": true, "description": true,
	}

	var setClauses []string
	var args []interface{}

	for field, value := range input {
		if allowedFields[field] {
			if value == "" {
				value = nil
			}
			setClauses = append(setClauses, fmt.Sprintf("%s = ?", field))
			args = append(args, value)
		}
	}

	if len(setClauses) == 0 {
		jsonError(w, "No valid fields to update", http.StatusUnprocessableEntity)
		return
	}

	args = append(args, id)
	sqlStr := fmt.Sprintf("UPDATE genres SET %s WHERE id = ?", strings.Join(setClauses, ", "))

	result, err := config.DB.Exec(sqlStr, args...)
	if err != nil {
		jsonError(w, "Failed to update genre: "+err.Error(), http.StatusInternalServerError)
		return
	}

	affected, _ := result.RowsAffected()
	jsonResponse(w, map[string]interface{}{
		"message":       "Genre updated successfully",
		"rows_affected": affected,
	}, http.StatusOK)
}

// DeleteGenre - DELETE /api/genres
func DeleteGenre(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if idVal, ok := input["id"]; ok {
		id := int64(idVal.(float64))
		result, err := config.DB.Exec("DELETE FROM genres WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete genre", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	if idsVal, ok := input["ids"]; ok {
		ids := idsVal.([]interface{})
		if len(ids) == 0 {
			jsonResponse(w, map[string]int{"deleted": 0}, http.StatusOK)
			return
		}

		placeholders := make([]string, len(ids))
		args := make([]interface{}, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args[i] = int64(id.(float64))
		}

		sqlStr := fmt.Sprintf("DELETE FROM genres WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(sqlStr, args...)
		if err != nil {
			jsonError(w, "Failed to delete genres", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportGenresCSV - GET /api/genres/export?ids=1,2,3
func ExportGenresCSV(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var ids []int64
	idsParam := r.URL.Query().Get("ids")
	if idsParam != "" {
		for _, idStr := range strings.Split(idsParam, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}

	var query string
	var args []interface{}

	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args = append(args, id)
		}
		query = fmt.Sprintf("SELECT id, name, description, created_at, updated_at FROM genres WHERE id IN (%s) ORDER BY id", strings.Join(placeholders, ","))
	} else {
		query = "SELECT id, name, description, created_at, updated_at FROM genres ORDER BY id"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch genres", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=genres_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"ID", "Name", "Description", "Created At", "Updated At"})

	for rows.Next() {
		var id int64
		var name, description sql.NullString
		var createdAt, updatedAt sql.NullTime

		if err := rows.Scan(&id, &name, &description, &createdAt, &updatedAt); err != nil {
			continue
		}

		writer.Write([]string{
			fmt.Sprintf("%d", id),
			nullStringToString(name),
			nullStringToString(description),
			formatDateTime(createdAt),
			formatDateTime(updatedAt),
		})
	}
}

// ImportGenresCSV - POST /api/genres/import
func ImportGenresCSV(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		jsonError(w, "Failed to read file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	headers, _ := reader.Read()

	if len(headers) > 0 {
		if len(headers[0]) >= 3 && headers[0][0] == 0xEF && headers[0][1] == 0xBB && headers[0][2] == 0xBF {
			headers[0] = headers[0][3:]
		}
		headers[0] = strings.TrimPrefix(headers[0], "\ufeff")
	}

	headerIndex := make(map[string]int)
	for i, h := range headers {
		normalized := strings.ToLower(strings.TrimSpace(h))
		normalized = strings.ReplaceAll(normalized, " ", "_")
		headerIndex[normalized] = i
	}

	var imported, updated, failed int

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(record) != len(headers) {
			failed++
			continue
		}

		getValue := func(name string) string {
			normalized := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
			if idx, ok := headerIndex[normalized]; ok && idx < len(record) {
				return strings.TrimSpace(record[idx])
			}
			return ""
		}

		idStr := getValue("id")
		name := getValue("name")
		description := getValue("description")

		if idStr != "" {
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil && id > 0 {
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM genres WHERE id = ?", id).Scan(&exists)
				if exists > 0 {
					_, err := config.DB.Exec("UPDATE genres SET name=?, description=?, updated_at=NOW() WHERE id=?",
						name, description, id)
					if err != nil {
						failed++
					} else {
						updated++
					}
					continue
				}
			}
		}

		_, err = config.DB.Exec("INSERT INTO genres (name, description, created_at, updated_at) VALUES (?, ?, NOW(), NOW())",
			name, description)
		if err != nil {
			failed++
		} else {
			imported++
		}
	}

	jsonResponse(w, map[string]int{"imported": imported, "updated": updated, "failed": failed}, http.StatusOK)
}
