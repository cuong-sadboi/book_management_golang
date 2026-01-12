package handlers

import (
	"book_management/config"
	"database/sql"
	"net/http"
)

// GetDashboardStats - GET /api/dashboard/stats
func GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	stats := make(map[string]interface{})

	// Total books
	var totalBooks int
	config.DB.QueryRow("SELECT COUNT(*) FROM books").Scan(&totalBooks)
	stats["total_books"] = totalBooks

	// Total genres
	var totalGenres int
	config.DB.QueryRow("SELECT COUNT(*) FROM genres").Scan(&totalGenres)
	stats["total_genres"] = totalGenres

	// Total authors
	var totalAuthors int
	config.DB.QueryRow("SELECT COUNT(*) FROM authors").Scan(&totalAuthors)
	stats["total_authors"] = totalAuthors

	// Total publishers
	var totalPublishers int
	config.DB.QueryRow("SELECT COUNT(*) FROM publishers").Scan(&totalPublishers)
	stats["total_publishers"] = totalPublishers

	// Total users
	var totalUsers int
	config.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	stats["total_users"] = totalUsers

	// Total rentals
	var totalRentals int
	config.DB.QueryRow("SELECT COUNT(*) FROM book_rentals WHERE deleted_at IS NULL").Scan(&totalRentals)
	stats["total_rentals"] = totalRentals

	// Active rentals
	var activeRentals int
	config.DB.QueryRow("SELECT COUNT(*) FROM book_rentals WHERE status = 'active' AND deleted_at IS NULL").Scan(&activeRentals)
	stats["active_rentals"] = activeRentals

	// Overdue rentals
	var overdueRentals int
	config.DB.QueryRow("SELECT COUNT(*) FROM book_rentals WHERE status = 'overdue' AND deleted_at IS NULL").Scan(&overdueRentals)
	stats["overdue_rentals"] = overdueRentals

	// Returned rentals
	var returnedRentals int
	config.DB.QueryRow("SELECT COUNT(*) FROM book_rentals WHERE status = 'returned' AND deleted_at IS NULL").Scan(&returnedRentals)
	stats["returned_rentals"] = returnedRentals

	// Rental books (books with is_rental = 1)
	var rentalBooks int
	config.DB.QueryRow("SELECT COUNT(*) FROM books WHERE is_rental = 1").Scan(&rentalBooks)
	stats["rental_books"] = rentalBooks

	// Sale books (books with is_rental = 0)
	var saleBooks int
	config.DB.QueryRow("SELECT COUNT(*) FROM books WHERE is_rental = 0").Scan(&saleBooks)
	stats["sale_books"] = saleBooks

	// Total stock
	var totalStock sql.NullInt64
	config.DB.QueryRow("SELECT SUM(stock) FROM books").Scan(&totalStock)
	if totalStock.Valid {
		stats["total_stock"] = totalStock.Int64
	} else {
		stats["total_stock"] = 0
	}

	jsonResponse(w, stats, http.StatusOK)
}

// GetTopBooks - GET /api/dashboard/top-books
func GetTopBooks(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	query := `
		SELECT 
			b.id,
			b.title,
			b.author,
			COUNT(DISTINCT ri.rental_id) as times_rented,
			COUNT(DISTINCT CASE WHEN br.status = 'active' THEN ri.rental_id END) as currently_renting
		FROM books b
		LEFT JOIN rental_items ri ON b.id = ri.book_id
		LEFT JOIN book_rentals br ON ri.rental_id = br.id AND br.deleted_at IS NULL
		WHERE b.is_rental = 1
		GROUP BY b.id, b.title, b.author
		HAVING times_rented > 0
		ORDER BY times_rented DESC, currently_renting DESC
		LIMIT 10
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		jsonError(w, "Failed to fetch top books: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, author sql.NullString
		var timesRented, currentlyRenting int

		if err := rows.Scan(&id, &title, &author, &timesRented, &currentlyRenting); err != nil {
			continue
		}

		books = append(books, map[string]interface{}{
			"id":                id,
			"title":             nullStringToString(title),
			"author":            nullStringToString(author),
			"times_rented":      timesRented,
			"currently_renting": currentlyRenting,
		})
	}

	if books == nil {
		books = []map[string]interface{}{}
	}

	jsonResponse(w, books, http.StatusOK)
}

// GetActivities - GET /api/dashboard/activities
func GetActivities(w http.ResponseWriter, r *http.Request) {
	if handleCORSPreflight(w, r) {
		return
	}

	query := `
		SELECT 
			br.id,
			CONCAT('Rental #', br.id, ' - ', u.name, ' rented ', 
				(SELECT GROUP_CONCAT(b.title SEPARATOR ', ') 
				 FROM rental_items ri 
				 JOIN books b ON ri.book_id = b.id 
				 WHERE ri.rental_id = br.id 
				 LIMIT 3)
			) as description,
			br.created_at as timestamp
		FROM book_rentals br
		LEFT JOIN users u ON br.user_id = u.id
		WHERE br.deleted_at IS NULL
		ORDER BY br.created_at DESC
		LIMIT 20
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		jsonError(w, "Failed to fetch activities: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var activities []map[string]interface{}
	for rows.Next() {
		var id int64
		var description sql.NullString
		var timestamp sql.NullTime

		if err := rows.Scan(&id, &description, &timestamp); err != nil {
			continue
		}

		activities = append(activities, map[string]interface{}{
			"id":          id,
			"description": nullStringToString(description),
			"timestamp":   nullTimeToString(timestamp),
		})
	}

	if activities == nil {
		activities = []map[string]interface{}{}
	}

	jsonResponse(w, activities, http.StatusOK)
}
