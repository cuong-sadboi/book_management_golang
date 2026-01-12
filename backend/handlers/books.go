package handlers

import (
	"book_management/config"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// GetAllBookIDs - GET /api/books/ids
func GetAllBookIDs(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))

	var whereSQL string
	var args []interface{}

	if q != "" {
		whereSQL = "WHERE title LIKE ? OR author LIKE ?"
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm, searchTerm)
	}

	query := fmt.Sprintf("SELECT id FROM books %s ORDER BY id", whereSQL)
	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch book IDs", http.StatusInternalServerError)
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

// GetBooks - GET /api/books
func GetBooks(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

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
		"id": true, "isbn": true, "title": true, "author": true,
		"year": true, "price": true, "stock": true, "created_at": true,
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
		whereClauses = append(whereClauses, "(title LIKE ? OR author LIKE ?)")
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm, searchTerm)
	}

	if genre := query.Get("genre"); genre != "" {
		whereClauses = append(whereClauses, "genre = ?")
		args = append(args, genre)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Count total
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM books %s", whereSQL)
	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count books: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Get data - query động dựa trên cột có sẵn
	offset := (page - 1) * perPage
	dataSQL := fmt.Sprintf("SELECT * FROM books %s ORDER BY %s %s LIMIT ? OFFSET ?",
		whereSQL, sort, dir)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch books: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Lấy tên các cột
	columns, err := rows.Columns()
	if err != nil {
		jsonError(w, "Failed to get columns: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var books []map[string]interface{}
	for rows.Next() {
		// Tạo slice để chứa giá trị
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		// Tạo map cho mỗi row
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
		books = append(books, row)
	}

	if books == nil {
		books = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": books,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// GetBook - GET /api/book?id=xxx
func GetBook(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	rows, err := config.DB.Query("SELECT * FROM books WHERE id = ? LIMIT 1", id)
	if err != nil {
		jsonError(w, "Failed to fetch book: "+err.Error(), http.StatusInternalServerError)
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
			jsonError(w, "Failed to scan book", http.StatusInternalServerError)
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
		jsonError(w, "Book not found", http.StatusNotFound)
	}
}

// CreateBook - POST /api/books
func CreateBook(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	title, ok := input["title"].(string)
	if !ok || title == "" {
		jsonError(w, "Title is required", http.StatusUnprocessableEntity)
		return
	}

	// Build dynamic INSERT
	var columns []string
	var placeholders []string
	var args []interface{}

	allowedFields := []string{"isbn", "title", "author", "publisher", "year", "genre", "price", "stock", "status", "is_rental", "shelf_location"}

	for _, field := range allowedFields {
		if val, exists := input[field]; exists && val != nil {
			columns = append(columns, field)
			placeholders = append(placeholders, "?")
			args = append(args, val)
		}
	}

	if len(columns) == 0 {
		jsonError(w, "No valid fields provided", http.StatusUnprocessableEntity)
		return
	}

	sql := fmt.Sprintf("INSERT INTO books (%s) VALUES (%s)",
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := config.DB.Exec(sql, args...)
	if err != nil {
		jsonError(w, "Failed to create book: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	jsonResponse(w, map[string]interface{}{"id": id, "message": "Book created successfully"}, http.StatusCreated)
}

// UpdateBook - PUT /api/books
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var input map[string]interface{}
	var coverImagePath string

	contentType := r.Header.Get("Content-Type")
	fmt.Printf("UpdateBook - Method: %s, Content-Type: %s\n", r.Method, contentType)

	if strings.HasPrefix(contentType, "multipart/form-data") {
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			fmt.Printf("ParseMultipartForm error: %v\n", err)
			jsonError(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
			return
		}

		input = make(map[string]interface{})
		for key, values := range r.MultipartForm.Value {
			if len(values) > 0 {
				input[key] = values[0]
				fmt.Printf("Form field: %s = %s\n", key, values[0])
			}
		}

		file, header, err := r.FormFile("cover_image")
		if err == nil {
			defer file.Close()
			fmt.Printf("File uploaded: %s, Size: %d, Type: %s\n",
				header.Filename, header.Size, header.Header.Get("Content-Type"))

			allowedTypes := map[string]bool{
				"image/jpeg": true,
				"image/jpg":  true,
				"image/png":  true,
				"image/webp": true,
			}

			contentType := header.Header.Get("Content-Type")
			if !allowedTypes[contentType] {
				fmt.Printf("Invalid file type: %s\n", contentType)
				jsonError(w, "Invalid file type. Only JPEG, PNG, WebP allowed", http.StatusBadRequest)
				return
			}

			uploadDir := "../public/uploads/covers"
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				fmt.Printf("Failed to create directory: %v\n", err)
				jsonError(w, "Failed to create upload directory", http.StatusInternalServerError)
				return
			}

			ext := filepath.Ext(header.Filename)
			newFilename := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), rand.Intn(1000), ext)
			filePath := filepath.Join(uploadDir, newFilename)

			dst, err := os.Create(filePath)
			if err != nil {
				fmt.Printf("Failed to create file: %v\n", err)
				jsonError(w, "Failed to save file", http.StatusInternalServerError)
				return
			}
			defer dst.Close()

			if _, err := io.Copy(dst, file); err != nil {
				fmt.Printf("Failed to write file: %v\n", err)
				jsonError(w, "Failed to write file", http.StatusInternalServerError)
				return
			}

			coverImagePath = "uploads/covers/" + newFilename
			fmt.Printf("File saved successfully: %s\n", coverImagePath)
		} else {
			fmt.Printf("No file uploaded or error: %v\n", err)
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			fmt.Printf("JSON decode error: %v\n", err)
			jsonError(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		fmt.Printf("JSON data received: %+v\n", input)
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
	case string:
		var err error
		id, err = strconv.ParseInt(v, 10, 64)
		if err != nil {
			jsonError(w, "Invalid ID format", http.StatusBadRequest)
			return
		}
	default:
		jsonError(w, "Invalid ID type", http.StatusBadRequest)
		return
	}

	fmt.Printf("Updating book ID: %d\n", id)

	delete(input, "id")
	delete(input, "_method")

	allowedFields := map[string]bool{
		"isbn": true, "title": true, "author": true, "publisher": true,
		"year": true, "genre": true, "price": true, "stock": true,
		"status": true, "is_rental": true, "shelf_location": true,
	}

	var setClauses []string
	var args []interface{}

	for field, value := range input {
		if allowedFields[field] {
			setClauses = append(setClauses, fmt.Sprintf("%s = ?", field))
			args = append(args, value)
			fmt.Printf("Setting field: %s = %v\n", field, value)
		}
	}

	if coverImagePath != "" {
		setClauses = append(setClauses, "cover_image = ?")
		args = append(args, coverImagePath)
		fmt.Printf("Setting cover_image: %s\n", coverImagePath)
	}

	if len(setClauses) == 0 {
		jsonError(w, "No valid fields to update", http.StatusUnprocessableEntity)
		return
	}

	args = append(args, id)
	sqlStr := fmt.Sprintf("UPDATE books SET %s WHERE id = ?", strings.Join(setClauses, ", "))
	fmt.Printf("SQL: %s\nArgs: %+v\n", sqlStr, args)

	result, err := config.DB.Exec(sqlStr, args...)
	if err != nil {
		fmt.Printf("Database error: %v\n", err)
		jsonError(w, "Failed to update book: "+err.Error(), http.StatusInternalServerError)
		return
	}

	affected, _ := result.RowsAffected()
	fmt.Printf("Rows affected: %d\n", affected)

	jsonResponse(w, map[string]interface{}{
		"message":       "Book updated successfully",
		"rows_affected": affected,
	}, http.StatusOK)
}

// DeleteBook - DELETE /api/books
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Single delete
	if idVal, ok := input["id"]; ok {
		id := int64(idVal.(float64))
		result, err := config.DB.Exec("DELETE FROM books WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete book", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	// Bulk delete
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

		sqlStr := fmt.Sprintf("DELETE FROM books WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(sqlStr, args...)
		if err != nil {
			jsonError(w, "Failed to delete books", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportCSV - GET /api/books/export?ids=1,2,3 or POST with JSON body
func ExportCSV(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var ids []int64

	// Check for IDs in query string
	idsParam := r.URL.Query().Get("ids")
	if idsParam != "" {
		idStrings := strings.Split(idsParam, ",")
		for _, idStr := range idStrings {
			if id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}

	// Build query
	var query string
	var args []interface{}

	if len(ids) > 0 {
		// Export only selected IDs
		placeholders := make([]string, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args = append(args, id)
		}
		query = fmt.Sprintf(`
			SELECT id, isbn, title, author, publisher, year, genre, price, stock, status, is_rental, shelf_location, cover_image, created_at, updated_at 
			FROM books 
			WHERE id IN (%s)
			ORDER BY id
		`, strings.Join(placeholders, ","))
	} else {
		// Export all
		query = `
			SELECT id, isbn, title, author, publisher, year, genre, price, stock, status, is_rental, shelf_location, cover_image, created_at, updated_at 
			FROM books 
			ORDER BY id
		`
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch books", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Define fixed columns for consistent export/import
	columns := []string{"ID", "ISBN", "Title", "Author", "Publisher", "Year", "Genre", "Price", "Stock", "Status", "Is Rental", "Shelf Location", "Cover Image", "Created At", "Updated At"}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=books_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Write BOM for Excel UTF-8 compatibility
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	writer.Write(columns)

	for rows.Next() {
		var id int64
		var isbn, title, author, publisher, genre, status, shelfLocation, coverImage sql.NullString
		var year, stock sql.NullInt64
		var price sql.NullFloat64
		var isRental sql.NullBool
		var createdAt, updatedAt sql.NullTime

		err := rows.Scan(&id, &isbn, &title, &author, &publisher, &year, &genre, &price, &stock, &status, &isRental, &shelfLocation, &coverImage, &createdAt, &updatedAt)
		if err != nil {
			fmt.Printf("Scan error: %v\n", err)
			continue
		}

		// Format is_rental as Yes/No for readability
		isRentalStr := "No"
		if isRental.Valid && isRental.Bool {
			isRentalStr = "Yes"
		}

		// Format price with currency
		priceStr := ""
		if price.Valid {
			priceStr = fmt.Sprintf("%.0f", price.Float64)
		}

		record := []string{
			fmt.Sprintf("%d", id),
			nullStringToString(isbn),
			nullStringToString(title),
			nullStringToString(author),
			nullStringToString(publisher),
			nullInt64ToString(year),
			nullStringToString(genre),
			priceStr,
			nullInt64ToString(stock),
			formatStatus(nullStringToString(status)),
			isRentalStr,
			nullStringToString(shelfLocation),
			nullStringToString(coverImage),
			formatDateTime(createdAt),
			formatDateTime(updatedAt),
		}
		writer.Write(record)
	}
}

// Helper function to format status
func formatStatus(status string) string {
	switch status {
	case "published":
		return "Published"
	case "out_of_print":
		return "Out of Print"
	default:
		return status
	}
}

// Helper function to format datetime
func formatDateTime(nt sql.NullTime) string {
	if nt.Valid {
		return nt.Time.Format("02/01/2006 15:04")
	}
	return ""
}

// Helper functions for CSV export
func nullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func nullInt64ToString(ni sql.NullInt64) string {
	if ni.Valid {
		return fmt.Sprintf("%d", ni.Int64)
	}
	return ""
}

func nullFloat64ToString(nf sql.NullFloat64) string {
	if nf.Valid {
		return fmt.Sprintf("%.2f", nf.Float64)
	}
	return ""
}

func nullBoolToString(nb sql.NullBool) string {
	if nb.Valid {
		if nb.Bool {
			return "1"
		}
		return "0"
	}
	return "0"
}

func nullTimeToString(nt sql.NullTime) string {
	if nt.Valid {
		return nt.Time.Format("2006-01-02 15:04:05")
	}
	return ""
}

// ImportCSV - POST /api/books/import
func ImportCSV(w http.ResponseWriter, r *http.Request) {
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

	// Read headers
	headers, err := reader.Read()
	if err != nil {
		jsonError(w, "Invalid CSV format", http.StatusBadRequest)
		return
	}

	// Clean BOM from first header if present
	if len(headers) > 0 {
		// Remove UTF-8 BOM bytes
		if len(headers[0]) >= 3 && headers[0][0] == 0xEF && headers[0][1] == 0xBB && headers[0][2] == 0xBF {
			headers[0] = headers[0][3:]
		}
		// Also handle string BOM
		headers[0] = strings.TrimPrefix(headers[0], "\ufeff")
	}

	fmt.Printf("CSV Headers: %v\n", headers)

	// Create header index map (case-insensitive)
	headerIndex := make(map[string]int)
	for i, h := range headers {
		// Normalize header name: lowercase and remove spaces
		normalized := strings.ToLower(strings.TrimSpace(h))
		// Also handle "Is Rental" -> "is rental" -> "is_rental"
		normalized = strings.ReplaceAll(normalized, " ", "_")
		headerIndex[normalized] = i
	}

	var imported, failed, updated int

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("Read error: %v\n", err)
			failed++
			continue
		}

		if len(record) != len(headers) {
			fmt.Printf("Column mismatch: expected %d, got %d\n", len(headers), len(record))
			failed++
			continue
		}

		// Get values by header name (case-insensitive)
		getValue := func(name string) string {
			normalized := strings.ToLower(strings.TrimSpace(name))
			normalized = strings.ReplaceAll(normalized, " ", "_")
			if idx, ok := headerIndex[normalized]; ok && idx < len(record) {
				return strings.TrimSpace(record[idx])
			}
			return ""
		}

		idStr := getValue("id")
		isbn := getValue("isbn")
		title := getValue("title")
		author := getValue("author")
		publisher := getValue("publisher")
		yearStr := getValue("year")
		genre := getValue("genre")
		priceStr := getValue("price")
		stockStr := getValue("stock")
		status := getValue("status")
		isRentalStr := getValue("is_rental")
		shelfLocation := getValue("shelf_location")
		coverImage := getValue("cover_image")

		// Parse numeric values
		var year, stock int64
		var price float64
		var isRental int

		if yearStr != "" {
			year, _ = strconv.ParseInt(yearStr, 10, 64)
		}
		if stockStr != "" {
			stock, _ = strconv.ParseInt(stockStr, 10, 64)
		}
		if priceStr != "" {
			price, _ = strconv.ParseFloat(priceStr, 64)
		}

		// Handle is_rental with multiple formats
		isRentalLower := strings.ToLower(isRentalStr)
		if isRentalStr == "1" || isRentalLower == "true" || isRentalLower == "yes" {
			isRental = 1
		}

		// Normalize status
		statusLower := strings.ToLower(status)
		if statusLower == "published" || status == "" {
			status = "published"
		} else if statusLower == "out of print" || statusLower == "out_of_print" {
			status = "out_of_print"
		}

		// Check if ID exists for update
		if idStr != "" {
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err == nil && id > 0 {
				// Check if book exists
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM books WHERE id = ?", id).Scan(&exists)

				if exists > 0 {
					// Update existing book
					_, err := config.DB.Exec(`
						UPDATE books SET 
							isbn = ?, title = ?, author = ?, publisher = ?, year = ?, genre = ?, 
							price = ?, stock = ?, status = ?, is_rental = ?, shelf_location = ?, cover_image = ?,
							updated_at = NOW()
						WHERE id = ?
					`, isbn, title, author, publisher, year, genre, price, stock, status, isRental, shelfLocation, coverImage, id)

					if err != nil {
						fmt.Printf("Update error for ID %d: %v\n", id, err)
						failed++
					} else {
						updated++
					}
					continue
				}
			}
		}

		// Insert new book
		_, err = config.DB.Exec(`
			INSERT INTO books (isbn, title, author, publisher, year, genre, price, stock, status, is_rental, shelf_location, cover_image, created_at, updated_at) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
		`, isbn, title, author, publisher, year, genre, price, stock, status, isRental, shelfLocation, coverImage)

		if err != nil {
			fmt.Printf("Insert error: %v\n", err)
			failed++
		} else {
			imported++
		}
	}

	jsonResponse(w, map[string]int{
		"imported": imported,
		"updated":  updated,
		"failed":   failed,
	}, http.StatusOK)
}

// Helper functions
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
}

func handleCORSPreflight(w http.ResponseWriter, r *http.Request) bool {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func jsonResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	enableCORS(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, statusCode int) {
	jsonResponse(w, map[string]string{"error": message}, statusCode)
}
