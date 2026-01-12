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

// GetAuthors - GET /api/authors
func GetAuthors(w http.ResponseWriter, r *http.Request) {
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

	// Count total
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM authors %s", whereSQL)
	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count authors: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Get data
	offset := (page - 1) * perPage
	dataSQL := fmt.Sprintf("SELECT * FROM authors %s ORDER BY %s %s LIMIT ? OFFSET ?",
		whereSQL, sort, dir)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch authors: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var authors []map[string]interface{}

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
		authors = append(authors, row)
	}

	if authors == nil {
		authors = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": authors,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// GetAuthor - GET /api/author?id=xxx
func GetAuthor(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid author ID", http.StatusBadRequest)
		return
	}

	rows, err := config.DB.Query("SELECT * FROM authors WHERE id = ? LIMIT 1", id)
	if err != nil {
		jsonError(w, "Failed to fetch author: "+err.Error(), http.StatusInternalServerError)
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
			jsonError(w, "Failed to scan author", http.StatusInternalServerError)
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
		jsonError(w, "Author not found", http.StatusNotFound)
	}
}

// CreateAuthor - POST /api/authors
func CreateAuthor(w http.ResponseWriter, r *http.Request) {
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

	allowedFields := []string{"name", "email", "nationality", "birth_year", "bio"}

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

	sql := fmt.Sprintf("INSERT INTO authors (%s) VALUES (%s)",
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := config.DB.Exec(sql, args...)
	if err != nil {
		jsonError(w, "Failed to create author: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	jsonResponse(w, map[string]interface{}{"id": id, "message": "Author created successfully"}, http.StatusCreated)
}

// UpdateAuthor - PUT /api/authors
func UpdateAuthor(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Debug logging
	fmt.Printf("Received update data: %+v\n", input)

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

	// Check if author exists
	var exists int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM authors WHERE id = ?", id).Scan(&exists)
	if err != nil || exists == 0 {
		jsonError(w, "Author not found", http.StatusNotFound)
		return
	}

	allowedFields := map[string]bool{
		"name": true, "email": true, "nationality": true,
		"birth_year": true, "bio": true, "biography": true,
		"birth_date": true, "website": true, "image_url": true,
	}

	var setClauses []string
	var args []interface{}

	for field, value := range input {
		if allowedFields[field] {
			// Handle empty strings and null values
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
	sqlStr := fmt.Sprintf("UPDATE authors SET %s WHERE id = ?", strings.Join(setClauses, ", "))

	fmt.Printf("Executing SQL: %s with args: %+v\n", sqlStr, args)

	result, err := config.DB.Exec(sqlStr, args...)
	if err != nil {
		fmt.Printf("Update error: %v\n", err)
		jsonError(w, "Failed to update author: "+err.Error(), http.StatusInternalServerError)
		return
	}

	affected, _ := result.RowsAffected()
	fmt.Printf("Rows affected: %d\n", affected)

	jsonResponse(w, map[string]interface{}{
		"message":       "Author updated successfully",
		"rows_affected": affected,
	}, http.StatusOK)
}

// DeleteAuthor - DELETE /api/authors
func DeleteAuthor(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if idVal, ok := input["id"]; ok {
		id := int64(idVal.(float64))
		result, err := config.DB.Exec("DELETE FROM authors WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete author", http.StatusInternalServerError)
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

		sqlStr := fmt.Sprintf("DELETE FROM authors WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(sqlStr, args...)
		if err != nil {
			jsonError(w, "Failed to delete authors", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportAuthorsCSV - GET /api/authors/export?ids=1,2,3
func ExportAuthorsCSV(w http.ResponseWriter, r *http.Request) {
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
		query = fmt.Sprintf("SELECT id, name, email, nationality, birth_year, bio, created_at, updated_at FROM authors WHERE id IN (%s) ORDER BY id", strings.Join(placeholders, ","))
	} else {
		query = "SELECT id, name, email, nationality, birth_year, bio, created_at, updated_at FROM authors ORDER BY id"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch authors", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=authors_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"ID", "Name", "Email", "Nationality", "Birth Year", "Bio", "Created At", "Updated At"})

	for rows.Next() {
		var id int64
		var name, email, nationality, bio sql.NullString
		var birthYear sql.NullInt64
		var createdAt, updatedAt sql.NullTime

		if err := rows.Scan(&id, &name, &email, &nationality, &birthYear, &bio, &createdAt, &updatedAt); err != nil {
			continue
		}

		writer.Write([]string{
			fmt.Sprintf("%d", id),
			nullStringToString(name),
			nullStringToString(email),
			nullStringToString(nationality),
			nullInt64ToString(birthYear),
			nullStringToString(bio),
			formatDateTime(createdAt),
			formatDateTime(updatedAt),
		})
	}
}

// ImportAuthorsCSV - POST /api/authors/import
func ImportAuthorsCSV(w http.ResponseWriter, r *http.Request) {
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
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		jsonError(w, "Invalid CSV format", http.StatusBadRequest)
		return
	}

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

	var imported, failed, updated int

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
			normalized := strings.ToLower(strings.TrimSpace(name))
			normalized = strings.ReplaceAll(normalized, " ", "_")
			if idx, ok := headerIndex[normalized]; ok && idx < len(record) {
				return strings.TrimSpace(record[idx])
			}
			return ""
		}

		idStr := getValue("id")
		name := getValue("name")
		email := getValue("email")
		nationality := getValue("nationality")
		birthYearStr := getValue("birth_year")
		bio := getValue("bio")

		var birthYear int64
		if birthYearStr != "" {
			birthYear, _ = strconv.ParseInt(birthYearStr, 10, 64)
		}

		if idStr != "" {
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err == nil && id > 0 {
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM authors WHERE id = ?", id).Scan(&exists)
				if exists > 0 {
					_, err := config.DB.Exec("UPDATE authors SET name = ?, email = ?, nationality = ?, birth_year = ?, bio = ?, updated_at = NOW() WHERE id = ?",
						name, email, nationality, birthYear, bio, id)
					if err != nil {
						failed++
					} else {
						updated++
					}
					continue
				}
			}
		}

		_, err = config.DB.Exec("INSERT INTO authors (name, email, nationality, birth_year, bio, created_at, updated_at) VALUES (?, ?, ?, ?, ?, NOW(), NOW())",
			name, email, nationality, birthYear, bio)
		if err != nil {
			failed++
		} else {
			imported++
		}
	}

	jsonResponse(w, map[string]int{"imported": imported, "updated": updated, "failed": failed}, http.StatusOK)
}
