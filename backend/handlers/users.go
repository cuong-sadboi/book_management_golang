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

// GetAllUserIDs - GET /api/users/ids
func GetAllUserIDs(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var whereSQL string
	var args []interface{}

	if q != "" {
		whereSQL = "WHERE name LIKE ? OR email LIKE ?"
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm, searchTerm)
	}

	query := fmt.Sprintf("SELECT id FROM users %s ORDER BY id", whereSQL)
	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch user IDs", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}

	if ids == nil {
		ids = []int64{}
	}

	jsonResponse(w, map[string][]int64{"ids": ids}, http.StatusOK)
}

// GetUsers - GET /api/users
func GetUsers(w http.ResponseWriter, r *http.Request) {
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
		"id": true, "name": true, "email": true, "created_at": true,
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
		whereClauses = append(whereClauses, "(name LIKE ? OR email LIKE ? OR username LIKE ?)")
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm, searchTerm, searchTerm)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereSQL)
	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	offset := (page - 1) * perPage
	dataSQL := fmt.Sprintf("SELECT * FROM users %s ORDER BY %s %s LIMIT ? OFFSET ?",
		whereSQL, sort, dir)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch users: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var users []map[string]interface{}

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
		users = append(users, row)
	}

	if users == nil {
		users = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": users,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// GetUser - GET /api/users?id=xxx
func GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	rows, err := config.DB.Query("SELECT * FROM users WHERE id = ? LIMIT 1", id)
	if err != nil {
		jsonError(w, "Failed to fetch user: "+err.Error(), http.StatusInternalServerError)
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
			jsonError(w, "Failed to scan user", http.StatusInternalServerError)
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
		jsonError(w, "User not found", http.StatusNotFound)
	}
}

// CreateUser - POST /api/users
func CreateUser(w http.ResponseWriter, r *http.Request) {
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

	allowedFields := []string{"name", "username", "email", "age", "location", "bio"}
	for _, field := range allowedFields {
		if val, exists := input[field]; exists && val != nil && val != "" {
			columns = append(columns, field)
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	}

	sql := fmt.Sprintf("INSERT INTO users (%s) VALUES (%s)",
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := config.DB.Exec(sql, args...)
	if err != nil {
		jsonError(w, "Failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	jsonResponse(w, map[string]interface{}{"id": id, "message": "User created successfully"}, http.StatusCreated)
}

// UpdateUser - PUT /api/users
func UpdateUser(w http.ResponseWriter, r *http.Request) {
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

	var exists int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", id).Scan(&exists)
	if err != nil || exists == 0 {
		jsonError(w, "User not found", http.StatusNotFound)
		return
	}

	allowedFields := map[string]bool{
		"name": true, "username": true, "email": true,
		"age": true, "location": true, "bio": true,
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
	sqlStr := fmt.Sprintf("UPDATE users SET %s WHERE id = ?", strings.Join(setClauses, ", "))

	result, err := config.DB.Exec(sqlStr, args...)
	if err != nil {
		jsonError(w, "Failed to update user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	affected, _ := result.RowsAffected()
	jsonResponse(w, map[string]interface{}{
		"message":       "User updated successfully",
		"rows_affected": affected,
	}, http.StatusOK)
}

// DeleteUser - DELETE /api/users
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if idVal, ok := input["id"]; ok {
		id := int64(idVal.(float64))
		result, err := config.DB.Exec("DELETE FROM users WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete user", http.StatusInternalServerError)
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

		sqlStr := fmt.Sprintf("DELETE FROM users WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(sqlStr, args...)
		if err != nil {
			jsonError(w, "Failed to delete users", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportUsersCSV - GET /api/users/export?ids=1,2,3
func ExportUsersCSV(w http.ResponseWriter, r *http.Request) {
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
		query = fmt.Sprintf("SELECT id, name, username, email, age, location, bio, created_at, updated_at FROM users WHERE id IN (%s) ORDER BY id", strings.Join(placeholders, ","))
	} else {
		query = "SELECT id, name, username, email, age, location, bio, created_at, updated_at FROM users ORDER BY id"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=users_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"ID", "Name", "Username", "Email", "Age", "Location", "Bio", "Created At", "Updated At"})

	for rows.Next() {
		var id int64
		var name, username, email, location, bio sql.NullString
		var age sql.NullInt64
		var createdAt, updatedAt sql.NullTime

		if err := rows.Scan(&id, &name, &username, &email, &age, &location, &bio, &createdAt, &updatedAt); err != nil {
			continue
		}

		writer.Write([]string{
			fmt.Sprintf("%d", id),
			nullStringToString(name),
			nullStringToString(username),
			nullStringToString(email),
			nullInt64ToString(age),
			nullStringToString(location),
			nullStringToString(bio),
			formatDateTime(createdAt),
			formatDateTime(updatedAt),
		})
	}
}

// ImportUsersCSV - POST /api/users/import
func ImportUsersCSV(w http.ResponseWriter, r *http.Request) {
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
		username := getValue("username")
		email := getValue("email")
		ageStr := getValue("age")
		location := getValue("location")
		bio := getValue("bio")

		var age int64
		if ageStr != "" {
			age, _ = strconv.ParseInt(ageStr, 10, 64)
		}

		if idStr != "" {
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil && id > 0 {
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", id).Scan(&exists)
				if exists > 0 {
					_, err := config.DB.Exec("UPDATE users SET name=?, username=?, email=?, age=?, location=?, bio=?, updated_at=NOW() WHERE id=?",
						name, username, email, age, location, bio, id)
					if err != nil {
						failed++
					} else {
						updated++
					}
					continue
				}
			}
		}

		_, err = config.DB.Exec("INSERT INTO users (name, username, email, age, location, bio, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())",
			name, username, email, age, location, bio)
		if err != nil {
			failed++
		} else {
			imported++
		}
	}

	jsonResponse(w, map[string]int{"imported": imported, "updated": updated, "failed": failed}, http.StatusOK)
}
