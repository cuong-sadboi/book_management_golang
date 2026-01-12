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

// GetAllPublisherIDs - GET /api/publishers/ids
func GetAllPublisherIDs(w http.ResponseWriter, r *http.Request) {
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

	rows, err := config.DB.Query(fmt.Sprintf("SELECT id FROM publishers %s ORDER BY id", whereSQL), args...)
	if err != nil {
		jsonError(w, "Failed to fetch publisher IDs", http.StatusInternalServerError)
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

// GetPublishers - GET /api/publishers
func GetPublishers(w http.ResponseWriter, r *http.Request) {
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

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM publishers %s", whereSQL)
	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count publishers: "+err.Error(), http.StatusInternalServerError)
		return
	}

	offset := (page - 1) * perPage
	dataSQL := fmt.Sprintf("SELECT * FROM publishers %s ORDER BY %s %s LIMIT ? OFFSET ?",
		whereSQL, sort, dir)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch publishers: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var publishers []map[string]interface{}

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
		publishers = append(publishers, row)
	}

	if publishers == nil {
		publishers = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": publishers,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// GetPublisher - GET /api/publisher?id=xxx
func GetPublisher(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid publisher ID", http.StatusBadRequest)
		return
	}

	rows, err := config.DB.Query("SELECT * FROM publishers WHERE id = ? LIMIT 1", id)
	if err != nil {
		jsonError(w, "Failed to fetch publisher: "+err.Error(), http.StatusInternalServerError)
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
			jsonError(w, "Failed to scan publisher", http.StatusInternalServerError)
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
		jsonError(w, "Publisher not found", http.StatusNotFound)
	}
}

// CreatePublisher - POST /api/publishers
func CreatePublisher(w http.ResponseWriter, r *http.Request) {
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

	allowedFields := []string{"name", "country", "founded_year", "website", "note"}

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

	sql := fmt.Sprintf("INSERT INTO publishers (%s) VALUES (%s)",
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := config.DB.Exec(sql, args...)
	if err != nil {
		jsonError(w, "Failed to create publisher: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	jsonResponse(w, map[string]interface{}{"id": id, "message": "Publisher created successfully"}, http.StatusCreated)
}

// UpdatePublisher - PUT /api/publishers
func UpdatePublisher(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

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

	// Check if publisher exists
	var exists int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM publishers WHERE id = ?", id).Scan(&exists)
	if err != nil || exists == 0 {
		jsonError(w, "Publisher not found", http.StatusNotFound)
		return
	}

	allowedFields := map[string]bool{
		"name": true, "country": true, "founded_year": true,
		"website": true, "note": true,
	}

	var setClauses []string
	var args []interface{}

	for field, value := range input {
		if allowedFields[field] {
			// Handle empty strings - keep them as empty strings, not NULL
			if value == nil {
				value = ""
			}
			// For founded_year, handle properly
			if field == "founded_year" {
				if value == "" || value == nil {
					value = nil
				} else {
					// Convert to int if it's a float
					switch v := value.(type) {
					case float64:
						value = int(v)
					case string:
						if v == "" {
							value = nil
						}
					}
				}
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
	sqlStr := fmt.Sprintf("UPDATE publishers SET %s WHERE id = ?", strings.Join(setClauses, ", "))

	fmt.Printf("Executing SQL: %s\n", sqlStr)
	fmt.Printf("With args: %+v\n", args)

	result, err := config.DB.Exec(sqlStr, args...)
	if err != nil {
		fmt.Printf("Update error: %v\n", err)
		jsonError(w, "Failed to update publisher: "+err.Error(), http.StatusInternalServerError)
		return
	}

	affected, _ := result.RowsAffected()
	fmt.Printf("Rows affected: %d\n", affected)

	if affected == 0 {
		jsonError(w, "No rows were updated", http.StatusNotFound)
		return
	}

	jsonResponse(w, map[string]interface{}{
		"message":       "Publisher updated successfully",
		"rows_affected": affected,
	}, http.StatusOK)
}

// DeletePublisher - DELETE /api/publishers
func DeletePublisher(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if idVal, ok := input["id"]; ok {
		id := int64(idVal.(float64))
		result, err := config.DB.Exec("DELETE FROM publishers WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete publisher", http.StatusInternalServerError)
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

		sqlStr := fmt.Sprintf("DELETE FROM publishers WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(sqlStr, args...)
		if err != nil {
			jsonError(w, "Failed to delete publishers", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportPublishersCSV - GET /api/publishers/export?ids=1,2,3
func ExportPublishersCSV(w http.ResponseWriter, r *http.Request) {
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
		query = fmt.Sprintf("SELECT id, name, country, founded_year, website, note, created_at, updated_at FROM publishers WHERE id IN (%s) ORDER BY id", strings.Join(placeholders, ","))
	} else {
		query = "SELECT id, name, country, founded_year, website, note, created_at, updated_at FROM publishers ORDER BY id"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch publishers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=publishers_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"ID", "Name", "Country", "Founded Year", "Website", "Note", "Created At", "Updated At"})

	for rows.Next() {
		var id int64
		var name, country, website, note sql.NullString
		var foundedYear sql.NullInt64
		var createdAt, updatedAt sql.NullTime

		if err := rows.Scan(&id, &name, &country, &foundedYear, &website, &note, &createdAt, &updatedAt); err != nil {
			continue
		}

		writer.Write([]string{
			fmt.Sprintf("%d", id),
			nullStringToString(name),
			nullStringToString(country),
			nullInt64ToString(foundedYear),
			nullStringToString(website),
			nullStringToString(note),
			formatDateTime(createdAt),
			formatDateTime(updatedAt),
		})
	}
}

// ImportPublishersCSV - POST /api/publishers/import
func ImportPublishersCSV(w http.ResponseWriter, r *http.Request) {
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
		country := getValue("country")
		foundedYearStr := getValue("founded_year")
		website := getValue("website")
		note := getValue("note")

		var foundedYear int64
		if foundedYearStr != "" {
			foundedYear, _ = strconv.ParseInt(foundedYearStr, 10, 64)
		}

		if idStr != "" {
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil && id > 0 {
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM publishers WHERE id = ?", id).Scan(&exists)
				if exists > 0 {
					_, err := config.DB.Exec("UPDATE publishers SET name=?, country=?, founded_year=?, website=?, note=?, updated_at=NOW() WHERE id=?",
						name, country, foundedYear, website, note, id)
					if err != nil {
						failed++
					} else {
						updated++
					}
					continue
				}
			}
		}

		_, err = config.DB.Exec("INSERT INTO publishers (name, country, founded_year, website, note, created_at, updated_at) VALUES (?, ?, ?, ?, ?, NOW(), NOW())",
			name, country, foundedYear, website, note)
		if err != nil {
			failed++
		} else {
			imported++
		}
	}

	jsonResponse(w, map[string]int{"imported": imported, "updated": updated, "failed": failed}, http.StatusOK)
}
