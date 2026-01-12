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
	"time"
)

// Auto-update overdue rentals
func updateOverdueRentals() {
	// Update book_rentals that are past due date and still active
	config.DB.Exec(`
		UPDATE book_rentals 
		SET status = 'overdue' 
		WHERE status = 'active' 
		AND due_date IS NOT NULL 
		AND due_date < NOW()
		AND deleted_at IS NULL
	`)

	// Also update rental_items that are past end_date and still active
	config.DB.Exec(`
		UPDATE rental_items 
		SET status = 'overdue' 
		WHERE status = 'active' 
		AND end_date IS NOT NULL 
		AND end_date < NOW()
	`)
}

// GetRentals - GET /api/rentals (list all)
func GetRentals(w http.ResponseWriter, r *http.Request) {
	// Auto-update overdue status
	updateOverdueRentals()

	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if perPage < 1 || perPage > 1000 {
		perPage = 10
	}

	q := strings.TrimSpace(query.Get("q"))
	status := strings.TrimSpace(query.Get("status"))

	var whereClauses []string
	var args []interface{}

	// Exclude soft-deleted rentals
	whereClauses = append(whereClauses, "r.deleted_at IS NULL")

	if q != "" {
		searchTerm := "%" + q + "%"
		whereClauses = append(whereClauses, "(u.name LIKE ? OR u.email LIKE ? OR r.notes LIKE ?)")
		args = append(args, searchTerm, searchTerm, searchTerm)
	}

	if status != "" {
		whereClauses = append(whereClauses, "r.status = ?")
		args = append(args, status)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Count
	countSQL := fmt.Sprintf(`
		SELECT COUNT(DISTINCT r.id) 
		FROM book_rentals r
		LEFT JOIN users u ON r.user_id = u.id
		%s`, whereSQL)

	var total int
	err := config.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		jsonError(w, "Failed to count rentals: "+err.Error(), http.StatusInternalServerError)
		return
	}

	offset := (page - 1) * perPage

	// Main query
	dataSQL := fmt.Sprintf(`
		SELECT 
			r.id,
			r.user_id,
			COALESCE(u.name, '') as user_name,
			COALESCE(u.email, '') as user_email,
			r.rental_date,
			r.due_date,
			r.return_date,
			r.status,
			r.notes
		FROM book_rentals r
		LEFT JOIN users u ON r.user_id = u.id
		%s 
		ORDER BY r.id DESC 
		LIMIT ? OFFSET ?`, whereSQL)

	args = append(args, perPage, offset)
	rows, err := config.DB.Query(dataSQL, args...)
	if err != nil {
		jsonError(w, "Failed to fetch rentals: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var rentals []map[string]interface{}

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

		// Get rental items (books) for this rental
		rentalID := row["id"]
		itemsSQL := `
			SELECT ri.*, b.title as book_title, b.author as book_author, 
			       b.isbn as book_isbn, b.cover_image
			FROM rental_items ri
			LEFT JOIN books b ON ri.book_id = b.id
			WHERE ri.rental_id = ?
		`
		itemRows, err := config.DB.Query(itemsSQL, rentalID)
		if err == nil {
			defer itemRows.Close()
			itemCols, _ := itemRows.Columns()
			var items []map[string]interface{}

			for itemRows.Next() {
				itemValues := make([]interface{}, len(itemCols))
				itemValuePtrs := make([]interface{}, len(itemCols))
				for i := range itemValues {
					itemValuePtrs[i] = &itemValues[i]
				}

				if err := itemRows.Scan(itemValuePtrs...); err == nil {
					item := make(map[string]interface{})
					for i, col := range itemCols {
						val := itemValues[i]
						switch v := val.(type) {
						case []byte:
							item[col] = string(v)
						case nil:
							item[col] = nil
						default:
							item[col] = v
						}
					}
					items = append(items, item)
				}
			}
			row["items"] = items
		}

		rentals = append(rentals, row)
	}

	if rentals == nil {
		rentals = []map[string]interface{}{}
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	response := map[string]interface{}{
		"data": rentals,
		"meta": map[string]int{
			"total":        total,
			"per_page":     perPage,
			"current_page": page,
			"last_page":    lastPage,
		},
	}

	jsonResponse(w, response, http.StatusOK)
}

// getRentalItems - helper to get items for a rental WITH COVER IMAGE (ONLY ONE VERSION)
func getRentalItems(rentalID int64) []map[string]interface{} {
	itemRows, err := config.DB.Query(`
		SELECT 
			ri.id,
			ri.rental_id,
			ri.book_id,
			ri.quantity,
			ri.start_date,
			ri.end_date,
			ri.status,
			COALESCE(b.isbn, '') as book_isbn,
			COALESCE(b.title, '') as book_title,
			COALESCE(b.author, '') as book_author,
			COALESCE(b.cover_image, '') as cover_image
		FROM rental_items ri
		LEFT JOIN books b ON ri.book_id = b.id
		WHERE ri.rental_id = ?
		ORDER BY ri.id`, rentalID)

	if err != nil {
		fmt.Printf("Error querying items for rental %d: %v\n", rentalID, err)
		return []map[string]interface{}{}
	}
	defer itemRows.Close()

	var items []map[string]interface{}
	for itemRows.Next() {
		var itemID, rID, bookID int64
		var quantity interface{}
		var startDate, endDate, itemStatus, bookISBN, bookTitle, bookAuthor, coverImage interface{}

		if err := itemRows.Scan(&itemID, &rID, &bookID, &quantity, &startDate, &endDate, &itemStatus, &bookISBN, &bookTitle, &bookAuthor, &coverImage); err != nil {
			fmt.Printf("Error scanning item: %v\n", err)
			continue
		}

		item := map[string]interface{}{
			"id":          itemID,
			"rental_id":   rID,
			"book_id":     bookID,
			"quantity":    formatValue(quantity),
			"start_date":  formatValue(startDate),
			"end_date":    formatValue(endDate),
			"status":      formatValue(itemStatus),
			"book_isbn":   formatValue(bookISBN),
			"book_title":  formatValue(bookTitle),
			"book_author": formatValue(bookAuthor),
			"cover_image": formatValue(coverImage),
		}
		items = append(items, item)
	}

	if items == nil {
		items = []map[string]interface{}{}
	}
	return items
}

func formatValue(val interface{}) interface{} {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case []byte:
		return string(v)
	default:
		return v
	}
}

// GetRental - GET /api/rentals?id=xxx (single rental)
func GetRental(w http.ResponseWriter, r *http.Request) {
	updateOverdueRentals()

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		jsonError(w, "ID parameter is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid rental ID", http.StatusBadRequest)
		return
	}

	fmt.Printf("GetRental: Fetching rental ID=%d\n", id)

	var rentalID, userID int64
	var rentalDate, dueDate, returnDate, status, notes, createdAt interface{}
	var userName, userEmail string

	err = config.DB.QueryRow(`
		SELECT 
			r.id,
			r.user_id,
			r.rental_date,
			r.due_date,
			r.return_date,
			r.status,
			r.notes,
			r.created_at,
			COALESCE(u.name, '') as user_name,
			COALESCE(u.email, '') as user_email
		FROM book_rentals r
		LEFT JOIN users u ON r.user_id = u.id
		WHERE r.id = ? AND r.deleted_at IS NULL`, id).Scan(
		&rentalID, &userID, &rentalDate, &dueDate, &returnDate, &status, &notes, &createdAt, &userName, &userEmail,
	)

	if err != nil {
		fmt.Printf("GetRental: Query error: %v\n", err)
		if err == sql.ErrNoRows {
			jsonError(w, "Rental not found", http.StatusNotFound)
		} else {
			jsonError(w, "Failed to fetch rental: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	fmt.Printf("GetRental: Found rental ID=%d, user=%s\n", rentalID, userName)

	items := getRentalItems(rentalID)
	fmt.Printf("GetRental: Found %d items\n", len(items))

	// Build book_titles
	var titles []string
	for _, item := range items {
		if title, ok := item["book_title"].(string); ok && title != "" {
			titles = append(titles, title)
		}
	}

	rental := map[string]interface{}{
		"id":          rentalID,
		"user_id":     userID,
		"user_name":   userName,
		"user_email":  userEmail,
		"rental_date": formatValue(rentalDate),
		"due_date":    formatValue(dueDate),
		"return_date": formatValue(returnDate),
		"status":      formatValue(status),
		"notes":       formatValue(notes),
		"created_at":  formatValue(createdAt),
		"items":       items,
		"book_titles": strings.Join(titles, ", "),
	}

	// Return wrapped in data like PHP
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rental,
	})
}

// CreateRental - POST /api/rentals
func CreateRental(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Check if this is an add_item action
	if action, ok := input["action"].(string); ok && action == "add_item" {
		addRentalItem(w, input)
		return
	}

	// Validate required fields
	userIDVal, ok := input["user_id"]
	if !ok || userIDVal == nil {
		jsonError(w, "user_id required", http.StatusUnprocessableEntity)
		return
	}
	userID := int64(userIDVal.(float64))

	// Validate items
	itemsVal, hasItems := input["items"].([]interface{})
	if !hasItems || len(itemsVal) == 0 {
		jsonError(w, "items required", http.StatusUnprocessableEntity)
		return
	}

	// Check user exists
	var userExists int
	config.DB.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", userID).Scan(&userExists)
	if userExists == 0 {
		jsonError(w, "User not found", http.StatusNotFound)
		return
	}

	// Validate books and stock
	booksNeeded := make(map[int64]int)
	for idx, itemVal := range itemsVal {
		item := itemVal.(map[string]interface{})
		bookIDVal, ok := item["book_id"].(float64)
		if !ok {
			jsonError(w, fmt.Sprintf("items[%d].book_id required", idx), http.StatusUnprocessableEntity)
			return
		}
		bookID := int64(bookIDVal)
		qty := 1
		if qVal, ok := item["quantity"].(float64); ok {
			qty = int(qVal)
		}
		booksNeeded[bookID] += qty
	}

	// Check all books exist and have enough stock
	for bookID, needed := range booksNeeded {
		var stock, isRental int
		var title string
		err := config.DB.QueryRow("SELECT title, stock, is_rental FROM books WHERE id = ?", bookID).Scan(&title, &stock, &isRental)
		if err != nil {
			jsonError(w, fmt.Sprintf("Book %d not found", bookID), http.StatusNotFound)
			return
		}
		if isRental == 0 {
			jsonError(w, fmt.Sprintf("Book %d is not available for rental", bookID), http.StatusUnprocessableEntity)
			return
		}
		if stock < needed {
			jsonError(w, fmt.Sprintf("Book %d out of stock (needed %d)", bookID, needed), http.StatusUnprocessableEntity)
			return
		}
	}

	// Get dates
	rentalDate := time.Now().Format("2006-01-02 15:04:05")
	if rd, ok := input["rental_date"].(string); ok && rd != "" {
		rentalDate = rd
	}

	var dueDate interface{} = nil
	if dd, ok := input["due_date"].(string); ok && dd != "" {
		dueDate = dd
	}

	notes := ""
	if n, ok := input["notes"].(string); ok {
		notes = n
	}

	// Begin transaction
	tx, err := config.DB.Begin()
	if err != nil {
		jsonError(w, "Failed to begin transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Insert book_rentals
	result, err := tx.Exec(`
		INSERT INTO book_rentals (user_id, rental_date, due_date, notes, status) 
		VALUES (?, ?, ?, ?, 'active')`,
		userID, rentalDate, dueDate, notes)
	if err != nil {
		jsonError(w, "Failed to create rental: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rentalID, _ := result.LastInsertId()

	// Insert rental_items (với user_id theo cấu trúc database)
	for _, itemVal := range itemsVal {
		item := itemVal.(map[string]interface{})
		bookID := int64(item["book_id"].(float64))
		qty := 1
		if qVal, ok := item["quantity"].(float64); ok {
			qty = int(qVal)
		}

		startDate := rentalDate
		if sd, ok := item["start_date"].(string); ok && sd != "" {
			startDate = sd
		}

		var endDate interface{} = dueDate
		if ed, ok := item["end_date"].(string); ok && ed != "" {
			endDate = ed
		}

		itemNotes := ""
		if n, ok := item["notes"].(string); ok {
			itemNotes = n
		}

		// Insert với user_id (theo cấu trúc database của bạn)
		_, err := tx.Exec(`
			INSERT INTO rental_items (rental_id, user_id, book_id, start_date, end_date, quantity, status, notes) 
			VALUES (?, ?, ?, ?, ?, ?, 'active', ?)`,
			rentalID, userID, bookID, startDate, endDate, qty, itemNotes)
		if err != nil {
			jsonError(w, "Failed to insert rental item: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Update book stock
		_, err = tx.Exec("UPDATE books SET stock = stock - ? WHERE id = ?", qty, bookID)
		if err != nil {
			jsonError(w, "Failed to update book stock: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Commit
	if err := tx.Commit(); err != nil {
		jsonError(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	// Fetch and return created rental
	items := getRentalItems(rentalID)

	var userName string
	config.DB.QueryRow("SELECT name FROM users WHERE id = ?", userID).Scan(&userName)

	response := map[string]interface{}{
		"id":          rentalID,
		"user_id":     userID,
		"user_name":   userName,
		"rental_date": rentalDate,
		"due_date":    dueDate,
		"status":      "active",
		"notes":       notes,
		"items":       items,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// addRentalItem - Add item to existing rental
func addRentalItem(w http.ResponseWriter, input map[string]interface{}) {
	rentalIDVal, ok := input["rental_id"]
	if !ok || rentalIDVal == nil {
		jsonError(w, "rental_id required", http.StatusUnprocessableEntity)
		return
	}
	rentalID := int64(rentalIDVal.(float64))

	bookIDVal, ok := input["book_id"]
	if !ok || bookIDVal == nil {
		jsonError(w, "book_id required", http.StatusUnprocessableEntity)
		return
	}
	bookID := int64(bookIDVal.(float64))

	qty := 1
	if qVal, ok := input["quantity"].(float64); ok {
		qty = int(qVal)
	}

	// Check rental exists
	var userID int64
	err := config.DB.QueryRow("SELECT user_id FROM book_rentals WHERE id = ? AND deleted_at IS NULL", rentalID).Scan(&userID)
	if err != nil {
		jsonError(w, "Rental not found", http.StatusNotFound)
		return
	}

	// Check book
	var stock, isRental int
	err = config.DB.QueryRow("SELECT stock, is_rental FROM books WHERE id = ?", bookID).Scan(&stock, &isRental)
	if err != nil {
		jsonError(w, "Book not found", http.StatusNotFound)
		return
	}
	if isRental == 0 {
		jsonError(w, "Book is not available for rental", http.StatusUnprocessableEntity)
		return
	}
	if stock < qty {
		jsonError(w, "Not enough stock", http.StatusUnprocessableEntity)
		return
	}

	startDate := input["start_date"]
	endDate := input["end_date"]
	notes := input["notes"]

	tx, _ := config.DB.Begin()
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO rental_items (rental_id, user_id, book_id, start_date, end_date, quantity, status, notes) 
		VALUES (?, ?, ?, ?, ?, ?, 'active', ?)`,
		rentalID, userID, bookID, startDate, endDate, qty, notes)
	if err != nil {
		jsonError(w, "Failed to add item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	itemID, _ := result.LastInsertId()

	tx.Exec("UPDATE books SET stock = stock - ? WHERE id = ?", qty, bookID)
	tx.Commit()

	// Get item with book info
	var item map[string]interface{}
	var bookTitle, bookISBN, bookAuthor string
	config.DB.QueryRow("SELECT title, isbn, author FROM books WHERE id = ?", bookID).Scan(&bookTitle, &bookISBN, &bookAuthor)

	item = map[string]interface{}{
		"id":          itemID,
		"rental_id":   rentalID,
		"book_id":     bookID,
		"quantity":    qty,
		"start_date":  startDate,
		"end_date":    endDate,
		"status":      "active",
		"book_title":  bookTitle,
		"book_isbn":   bookISBN,
		"book_author": bookAuthor,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    item,
	})
}

// UpdateRental - PUT /api/rentals
func UpdateRental(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		fmt.Printf("JSON decode error: %v\n", err)
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("=== UPDATE RENTAL REQUEST ===\n")
	fmt.Printf("Input data: %+v\n", input)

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
		fmt.Printf("Invalid ID type: %T\n", idVal)
		jsonError(w, "Invalid ID format", http.StatusUnprocessableEntity)
		return
	}

	fmt.Printf("Updating rental ID: %d\n", id)

	// Check if rental exists and get user_id
	var exists int
	var currentUserID int64
	checkSQL := "SELECT COUNT(*), COALESCE(user_id, 0) FROM book_rentals WHERE id = ? AND deleted_at IS NULL"
	err := config.DB.QueryRow(checkSQL, id).Scan(&exists, &currentUserID)
	if err != nil || exists == 0 {
		fmt.Printf("Rental not found: ID=%d, err=%v\n", id, err)
		jsonError(w, "Rental not found", http.StatusNotFound)
		return
	}

	fmt.Printf("Found rental ID=%d, current user_id=%d\n", id, currentUserID)

	delete(input, "id")

	// Begin transaction
	tx, err := config.DB.Begin()
	if err != nil {
		fmt.Printf("Failed to begin transaction: %v\n", err)
		jsonError(w, "Failed to begin transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Update book_rentals table
	var setClauses []string
	var args []interface{}

	allowedFields := map[string]bool{
		"user_id": true, "rental_date": true, "due_date": true,
		"return_date": true, "status": true, "notes": true,
	}

	// Get user_id for rental_items
	var newUserID int64
	if userIDVal, ok := input["user_id"]; ok {
		switch v := userIDVal.(type) {
		case float64:
			newUserID = int64(v)
		case int:
			newUserID = int64(v)
		case int64:
			newUserID = v
		default:
			newUserID = currentUserID
		}
	} else {
		newUserID = currentUserID
	}

	fmt.Printf("User ID for update: %d\n", newUserID)

	for field, value := range input {
		if field == "book_ids" {
			continue // Handle separately
		}
		if allowedFields[field] {
			if field == "return_date" && (value == "" || value == nil) {
				value = nil
			}
			setClauses = append(setClauses, fmt.Sprintf("%s = ?", field))
			args = append(args, value)
			fmt.Printf("Setting field: %s = %v\n", field, value)
		}
	}

	// Always update updated_at
	setClauses = append(setClauses, "updated_at = NOW()")

	if len(setClauses) > 0 {
		args = append(args, id)
		sqlStr := fmt.Sprintf("UPDATE book_rentals SET %s WHERE id = ?", strings.Join(setClauses, ", "))
		fmt.Printf("Update rental SQL: %s\nArgs: %+v\n", sqlStr, args)

		result, err := tx.Exec(sqlStr, args...)
		if err != nil {
			fmt.Printf("Database error updating rental: %v\n", err)
			jsonError(w, "Failed to update rental: "+err.Error(), http.StatusInternalServerError)
			return
		}

		affected, _ := result.RowsAffected()
		fmt.Printf("Rental rows affected: %d\n", affected)
	}

	// Update rental items if book_ids provided
	if bookIds, ok := input["book_ids"].([]interface{}); ok && len(bookIds) > 0 {
		fmt.Printf("Updating rental items with book_ids: %+v\n", bookIds)

		// Delete old items
		deleteSQL := "DELETE FROM rental_items WHERE rental_id = ?"
		result, err := tx.Exec(deleteSQL, id)
		if err != nil {
			fmt.Printf("Failed to delete old items: %v\n", err)
		} else {
			deleted, _ := result.RowsAffected()
			fmt.Printf("Deleted %d old rental items\n", deleted)
		}

		// Get due_date for end_date
		var dueDate interface{}
		if dd, ok := input["due_date"]; ok {
			dueDate = dd
		}

		// Insert new items
		insertItemSQL := `
			INSERT INTO rental_items (rental_id, user_id, book_id, start_date, end_date, quantity, status) 
			VALUES (?, ?, ?, NOW(), ?, 1, 'active')
		`

		for _, bookID := range bookIds {
			var bid int64
			switch v := bookID.(type) {
			case float64:
				bid = int64(v)
			case int:
				bid = int64(v)
			case int64:
				bid = v
			default:
				fmt.Printf("Invalid book ID type: %T\n", bookID)
				continue
			}

			fmt.Printf("Inserting rental_item: rental_id=%d, user_id=%d, book_id=%d, end_date=%v\n",
				id, newUserID, bid, dueDate)

			result, err := tx.Exec(insertItemSQL, id, newUserID, bid, dueDate)
			if err != nil {
				fmt.Printf("Failed to insert rental item: %v\n", err)
			} else {
				itemID, _ := result.LastInsertId()
				fmt.Printf("Inserted rental_item ID: %d\n", itemID)
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		fmt.Printf("Failed to commit transaction: %v\n", err)
		jsonError(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	fmt.Printf("=== UPDATE COMPLETE ===\n")

	jsonResponse(w, map[string]interface{}{
		"message": "Rental updated successfully",
		"success": true,
	}, http.StatusOK)
}

// DeleteRental - DELETE /api/rentals
func DeleteRental(w http.ResponseWriter, r *http.Request) {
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

		// Delete rental items first (if no CASCADE)
		config.DB.Exec("DELETE FROM rental_items WHERE rental_id = ?", id)

		// Delete rental
		result, err := config.DB.Exec("DELETE FROM book_rentals WHERE id = ?", id)
		if err != nil {
			jsonError(w, "Failed to delete rental", http.StatusInternalServerError)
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

		// Delete rental items first
		itemSQL := fmt.Sprintf("DELETE FROM rental_items WHERE rental_id IN (%s)", strings.Join(placeholders, ","))
		config.DB.Exec(itemSQL, args...)

		// Delete rentals
		rentalSQL := fmt.Sprintf("DELETE FROM book_rentals WHERE id IN (%s)", strings.Join(placeholders, ","))
		result, err := config.DB.Exec(rentalSQL, args...)
		if err != nil {
			jsonError(w, "Failed to delete rentals", http.StatusInternalServerError)
			return
		}
		affected, _ := result.RowsAffected()
		jsonResponse(w, map[string]int64{"deleted": affected}, http.StatusOK)
		return
	}

	jsonError(w, "ID or IDs required", http.StatusUnprocessableEntity)
}

// ExportRentalsCSV - GET /api/rentals/export?ids=1,2,3
// Export đầy đủ data từ book_rentals và rental_items
func ExportRentalsCSV(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	var ids []int64
	idsParam := r.URL.Query().Get("ids")

	fmt.Printf("=== ExportRentalsCSV ===\n")
	fmt.Printf("Raw idsParam: '%s'\n", idsParam)

	if idsParam != "" {
		idStrings := strings.Split(idsParam, ",")
		for _, idStr := range idStrings {
			idStr = strings.TrimSpace(idStr)
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
	}

	fmt.Printf("Parsed IDs: %v\n", ids)

	var query string
	var args []interface{}

	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args = append(args, id)
		}
		query = fmt.Sprintf(`
			SELECT r.id, r.user_id, u.name as user_name, u.email as user_email,
				   r.rental_date, r.due_date, r.return_date, r.status, r.notes,
				   r.created_at, r.updated_at
			FROM book_rentals r
			LEFT JOIN users u ON r.user_id = u.id
			WHERE r.id IN (%s) AND r.deleted_at IS NULL
			ORDER BY r.id
		`, strings.Join(placeholders, ","))
	} else {
		query = `
			SELECT r.id, r.user_id, u.name as user_name, u.email as user_email,
				   r.rental_date, r.due_date, r.return_date, r.status, r.notes,
				   r.created_at, r.updated_at
			FROM book_rentals r
			LEFT JOIN users u ON r.user_id = u.id
			WHERE r.deleted_at IS NULL
			ORDER BY r.id
		`
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		fmt.Printf("Query error: %v\n", err)
		jsonError(w, "Failed to fetch rentals: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=rentals_export.csv")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Header bao gồm đầy đủ thông tin để import lại
	writer.Write([]string{
		"Rental ID",
		"User ID",
		"User Name",
		"User Email",
		"Book IDs",    // Comma separated: 1,2,3
		"Book Titles", // Semicolon separated: Book1; Book2
		"Book ISBNs",  // Semicolon separated
		"Quantities",  // Comma separated: 1,1,2
		"Rental Date",
		"Due Date",
		"Return Date",
		"Status",
		"Notes",
		"Created At",
		"Updated At",
	})

	rowCount := 0
	for rows.Next() {
		var id int64
		var userID sql.NullInt64
		var userName, userEmail, status, notes sql.NullString
		var rentalDate, dueDate, returnDate, createdAt, updatedAt sql.NullTime

		err := rows.Scan(&id, &userID, &userName, &userEmail, &rentalDate, &dueDate, &returnDate, &status, &notes, &createdAt, &updatedAt)
		if err != nil {
			fmt.Printf("Scan error: %v\n", err)
			continue
		}

		// Get rental items details
		bookIDs, bookTitles, bookISBNs, quantities := getRentalItemsForExport(id)

		record := []string{
			fmt.Sprintf("%d", id),
			nullInt64ToString(userID),
			nullStringToString(userName),
			nullStringToString(userEmail),
			bookIDs,
			bookTitles,
			bookISBNs,
			quantities,
			formatDateTimeForExport(rentalDate),
			formatDateTimeForExport(dueDate),
			formatDateTimeForExport(returnDate),
			nullStringToString(status),
			nullStringToString(notes),
			formatDateTimeForExport(createdAt),
			formatDateTimeForExport(updatedAt),
		}
		writer.Write(record)
		rowCount++
	}

	fmt.Printf("Exported %d rows\n", rowCount)
}

// Helper function to get rental items for export
func getRentalItemsForExport(rentalID int64) (bookIDs, bookTitles, bookISBNs, quantities string) {
	rows, err := config.DB.Query(`
		SELECT ri.book_id, COALESCE(b.title, ''), COALESCE(b.isbn, ''), ri.quantity
		FROM rental_items ri
		LEFT JOIN books b ON ri.book_id = b.id
		WHERE ri.rental_id = ?
		ORDER BY ri.id
	`, rentalID)
	if err != nil {
		return "", "", "", ""
	}
	defer rows.Close()

	var ids []string
	var titles []string
	var isbns []string
	var qtys []string

	for rows.Next() {
		var bookID int64
		var title, isbn string
		var quantity int

		if rows.Scan(&bookID, &title, &isbn, &quantity) == nil {
			ids = append(ids, fmt.Sprintf("%d", bookID))
			titles = append(titles, title)
			isbns = append(isbns, isbn)
			qtys = append(qtys, fmt.Sprintf("%d", quantity))
		}
	}

	return strings.Join(ids, ","), strings.Join(titles, "; "), strings.Join(isbns, "; "), strings.Join(qtys, ",")
}

// Helper function to format datetime for export (consistent format)
func formatDateTimeForExport(nt sql.NullTime) string {
	if nt.Valid {
		return nt.Time.Format("2006-01-02 15:04:05")
	}
	return ""
}

// ImportRentalsCSV - POST /api/rentals/import
// Import đầy đủ data để tạo book_rentals và rental_items
func ImportRentalsCSV(w http.ResponseWriter, r *http.Request) {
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

	// Clean BOM from first header
	if len(headers) > 0 {
		if len(headers[0]) >= 3 && headers[0][0] == 0xEF && headers[0][1] == 0xBB && headers[0][2] == 0xBF {
			headers[0] = headers[0][3:]
		}
		headers[0] = strings.TrimPrefix(headers[0], "\ufeff")
	}

	fmt.Printf("Import CSV Headers: %v\n", headers)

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
		if err != nil {
			fmt.Printf("Read error: %v\n", err)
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

		rentalIdStr := getValue("rental_id")
		if rentalIdStr == "" {
			rentalIdStr = getValue("id")
		}
		userIdStr := getValue("user_id")
		userName := getValue("user_name")
		userEmail := getValue("user_email")
		bookIdsStr := getValue("book_ids")       // Format: "1,2,3"
		bookTitlesStr := getValue("book_titles") // Format: "Book1; Book2"
		quantitiesStr := getValue("quantities")  // Format: "1,1,2"
		rentalDateStr := getValue("rental_date")
		dueDateStr := getValue("due_date")
		returnDateStr := getValue("return_date")
		status := getValue("status")
		notes := getValue("notes")

		fmt.Printf("Processing row: RentalID=%s, UserID=%s, BookIDs=%s\n", rentalIdStr, userIdStr, bookIdsStr)

		// Parse user_id
		var userId int64
		if userIdStr != "" {
			userId, _ = strconv.ParseInt(userIdStr, 10, 64)
		}

		// If no user_id but have user_email, try to find user
		if userId == 0 && userEmail != "" {
			config.DB.QueryRow("SELECT id FROM users WHERE email = ?", userEmail).Scan(&userId)
		}

		// If still no user_id but have user_name, try to find user
		if userId == 0 && userName != "" {
			config.DB.QueryRow("SELECT id FROM users WHERE name = ?", userName).Scan(&userId)
		}

		// Validate user exists
		if userId == 0 {
			fmt.Printf("No valid user found for row\n")
			failed++
			continue
		}

		var userExists int
		config.DB.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", userId).Scan(&userExists)
		if userExists == 0 {
			fmt.Printf("User ID %d not found\n", userId)
			failed++
			continue
		}

		// Normalize status
		statusLower := strings.ToLower(status)
		if statusLower == "" {
			status = "active"
		} else if statusLower == "active" || statusLower == "returned" || statusLower == "overdue" {
			status = statusLower
		} else {
			status = "active"
		}

		// Parse dates
		var rentalDate interface{} = nil
		if rentalDateStr != "" {
			rentalDate = parseImportDate(rentalDateStr)
		}
		if rentalDate == nil {
			rentalDate = time.Now().Format("2006-01-02 15:04:05")
		}

		var dueDate interface{} = nil
		if dueDateStr != "" {
			dueDate = parseImportDate(dueDateStr)
		}

		var returnDate interface{} = nil
		if returnDateStr != "" {
			returnDate = parseImportDate(returnDateStr)
		}

		// Parse book IDs and quantities
		var bookIds []int64
		var quantities []int

		// Parse book IDs (comma separated)
		if bookIdsStr != "" {
			idParts := strings.Split(bookIdsStr, ",")
			for _, idPart := range idParts {
				if bookId, err := strconv.ParseInt(strings.TrimSpace(idPart), 10, 64); err == nil && bookId > 0 {
					bookIds = append(bookIds, bookId)
				}
			}
		}

		// If no book IDs, try to find by titles
		if len(bookIds) == 0 && bookTitlesStr != "" {
			titles := strings.Split(bookTitlesStr, ";")
			for _, title := range titles {
				title = strings.TrimSpace(title)
				if title == "" {
					continue
				}
				var bookId int64
				err := config.DB.QueryRow("SELECT id FROM books WHERE title = ? OR title LIKE ?", title, "%"+title+"%").Scan(&bookId)
				if err == nil && bookId > 0 {
					bookIds = append(bookIds, bookId)
				}
			}
		}

		// Parse quantities (comma separated)
		if quantitiesStr != "" {
			qtyParts := strings.Split(quantitiesStr, ",")
			for _, qtyPart := range qtyParts {
				if qty, err := strconv.Atoi(strings.TrimSpace(qtyPart)); err == nil && qty > 0 {
					quantities = append(quantities, qty)
				}
			}
		}

		// Default quantity to 1 for each book if not specified
		for len(quantities) < len(bookIds) {
			quantities = append(quantities, 1)
		}

		fmt.Printf("Parsed: bookIds=%v, quantities=%v\n", bookIds, quantities)

		// Begin transaction
		tx, err := config.DB.Begin()
		if err != nil {
			fmt.Printf("Transaction error: %v\n", err)
			failed++
			continue
		}

		// Check if updating existing rental
		if rentalIdStr != "" {
			rentalId, err := strconv.ParseInt(rentalIdStr, 10, 64)
			if err == nil && rentalId > 0 {
				var exists int
				config.DB.QueryRow("SELECT COUNT(*) FROM book_rentals WHERE id = ? AND deleted_at IS NULL", rentalId).Scan(&exists)
				if exists > 0 {
					// Update existing rental
					_, err := tx.Exec(`
						UPDATE book_rentals 
						SET user_id = ?, rental_date = ?, due_date = ?, return_date = ?, status = ?, notes = ?, updated_at = NOW()
						WHERE id = ?
					`, userId, rentalDate, dueDate, returnDate, status, notes, rentalId)

					if err != nil {
						fmt.Printf("Update rental error: %v\n", err)
						tx.Rollback()
						failed++
						continue
					}

					// Update rental_items if books provided
					if len(bookIds) > 0 {
						// Delete old items and restore stock
						oldItems, _ := config.DB.Query("SELECT book_id, quantity FROM rental_items WHERE rental_id = ?", rentalId)
						if oldItems != nil {
							for oldItems.Next() {
								var oldBookId int64
								var oldQty int
								if oldItems.Scan(&oldBookId, &oldQty) == nil {
									tx.Exec("UPDATE books SET stock = stock + ? WHERE id = ?", oldQty, oldBookId)
								}
							}
							oldItems.Close()
						}

						// Delete old items
						tx.Exec("DELETE FROM rental_items WHERE rental_id = ?", rentalId)

						// Insert new items
						for i, bookId := range bookIds {
							qty := 1
							if i < len(quantities) {
								qty = quantities[i]
							}

							_, err := tx.Exec(`
								INSERT INTO rental_items (rental_id, user_id, book_id, start_date, end_date, quantity, status) 
								VALUES (?, ?, ?, ?, ?, ?, ?)
							`, rentalId, userId, bookId, rentalDate, dueDate, qty, status)
							if err != nil {
								fmt.Printf("Insert rental_item error: %v\n", err)
							}

							// Update stock for active rentals
							if status == "active" {
								tx.Exec("UPDATE books SET stock = stock - ? WHERE id = ? AND stock >= ?", qty, bookId, qty)
							}
						}
					}

					if err := tx.Commit(); err != nil {
						tx.Rollback()
						failed++
						continue
					}
					updated++
					continue
				}
			}
		}

		// Insert new rental
		result, err := tx.Exec(`
			INSERT INTO book_rentals (user_id, rental_date, due_date, return_date, status, notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
		`, userId, rentalDate, dueDate, returnDate, status, notes)

		if err != nil {
			fmt.Printf("Insert rental error: %v\n", err)
			tx.Rollback()
			failed++
			continue
		}

		rentalId, _ := result.LastInsertId()
		fmt.Printf("Created rental ID: %d\n", rentalId)

		// Insert rental_items
		if len(bookIds) > 0 {
			for i, bookId := range bookIds {
				qty := 1
				if i < len(quantities) {
					qty = quantities[i]
				}

				// Check book exists
				var stock, isRental int
				err := config.DB.QueryRow("SELECT stock, is_rental FROM books WHERE id = ?", bookId).Scan(&stock, &isRental)
				if err != nil {
					fmt.Printf("Book %d not found\n", bookId)
					continue
				}

				// Insert rental_item
				_, err = tx.Exec(`
					INSERT INTO rental_items (rental_id, user_id, book_id, start_date, end_date, quantity, status) 
					VALUES (?, ?, ?, ?, ?, ?, ?)
				`, rentalId, userId, bookId, rentalDate, dueDate, qty, status)

				if err != nil {
					fmt.Printf("Insert rental_item error for book %d: %v\n", bookId, err)
					continue
				}

				// Update book stock (only for active rentals)
				if status == "active" && stock >= qty {
					tx.Exec("UPDATE books SET stock = stock - ? WHERE id = ?", qty, bookId)
				}
			}
		}

		if err := tx.Commit(); err != nil {
			fmt.Printf("Commit error: %v\n", err)
			tx.Rollback()
			failed++
			continue
		}

		imported++
	}

	fmt.Printf("Import complete: imported=%d, updated=%d, failed=%d\n", imported, updated, failed)
	jsonResponse(w, map[string]int{"imported": imported, "updated": updated, "failed": failed}, http.StatusOK)
}

// GetAllRentalIDs - GET /api/rentals/ids
func GetAllRentalIDs(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))

	var whereClauses []string
	var args []interface{}

	whereClauses = append(whereClauses, "r.deleted_at IS NULL")

	if q != "" {
		whereClauses = append(whereClauses, "(u.name LIKE ? OR u.email LIKE ?)")
		searchTerm := "%" + q + "%"
		args = append(args, searchTerm, searchTerm)
	}

	if status != "" {
		whereClauses = append(whereClauses, "r.status = ?")
		args = append(args, status)
	}

	whereSQL := "WHERE " + strings.Join(whereClauses, " AND ")

	query := fmt.Sprintf(`
		SELECT DISTINCT r.id 
		FROM book_rentals r
		LEFT JOIN users u ON r.user_id = u.id
		%s 
		ORDER BY r.id DESC
	`, whereSQL)

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch rental IDs", http.StatusInternalServerError)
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

// Helper function to parse various date formats from CSV
func parseImportDate(dateStr string) interface{} {
	if dateStr == "" {
		return nil
	}

	// Try various date formats
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02",
		"02/01/2006 15:04",
		"02/01/2006",
		"01/02/2006 15:04",
		"01/02/2006",
		"15:04 02/01/2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t.Format("2006-01-02 15:04:05")
		}
	}

	// Return original string if no format matches
	return dateStr
}

// Helper functions (keep only one set)
func nullInt64ToInterface(ni sql.NullInt64) interface{} {
	if ni.Valid {
		return ni.Int64
	}
	return nil
}

func nullTimeToInterface(nt sql.NullTime) interface{} {
	if nt.Valid {
		return nt.Time.Format("2006-01-02T15:04:05Z")
	}
	return nil
}

func nullInt64ToInt(ni sql.NullInt64) int {
	if ni.Valid {
		return int(ni.Int64)
	}
	return 0
}
