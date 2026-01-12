package main

import (
	"book_management/config"
	"book_management/handlers"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func main() {
	config.InitDB()
	defer config.DB.Close()

	// ========== BOOKS ROUTES ==========
	http.HandleFunc("/api/books/ids", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetAllBookIDs(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/books/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/books/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/books", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetBook(w, r)
			} else {
				handlers.GetBooks(w, r)
			}
		case "POST":
			contentType := r.Header.Get("Content-Type")
			if strings.HasPrefix(contentType, "multipart/form-data") {
				// Check if it's an update request
				r.ParseMultipartForm(10 << 20)
				if r.FormValue("_method") == "PUT" || r.FormValue("id") != "" {
					handlers.UpdateBook(w, r)
					return
				}
			}
			handlers.CreateBook(w, r)
		case "PUT":
			handlers.UpdateBook(w, r)
		case "DELETE":
			handlers.DeleteBook(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/book", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodOptions:
			handlers.GetBook(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== AUTHORS ROUTES ==========
	http.HandleFunc("/api/authors/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportAuthorsCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	//vannv@83.com.vn
	http.HandleFunc("/api/authors/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportAuthorsCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/authors", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetAuthor(w, r)
			} else {
				handlers.GetAuthors(w, r)
			}
		case "POST":
			handlers.CreateAuthor(w, r)
		case "PUT":
			handlers.UpdateAuthor(w, r)
		case "DELETE":
			handlers.DeleteAuthor(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== PUBLISHERS ROUTES ==========
	http.HandleFunc("/api/publishers/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportPublishersCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/publishers/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportPublishersCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/publishers", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetPublisher(w, r)
			} else {
				handlers.GetPublishers(w, r)
			}
		case "POST":
			handlers.CreatePublisher(w, r)
		case "PUT":
			handlers.UpdatePublisher(w, r)
		case "DELETE":
			handlers.DeletePublisher(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== GENRES ROUTES ==========
	http.HandleFunc("/api/genres/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportGenresCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/genres/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportGenresCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/genres", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetGenre(w, r)
			} else {
				handlers.GetGenres(w, r)
			}
		case "POST":
			handlers.CreateGenre(w, r)
		case "PUT":
			handlers.UpdateGenre(w, r)
		case "DELETE":
			handlers.DeleteGenre(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== USERS ROUTES ==========
	http.HandleFunc("/api/users/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportUsersCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/users/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportUsersCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/users", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetUser(w, r)
			} else {
				handlers.GetUsers(w, r)
			}
		case "POST":
			handlers.CreateUser(w, r)
		case "PUT":
			handlers.UpdateUser(w, r)
		case "DELETE":
			handlers.DeleteUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== RENTALS ROUTES ==========
	http.HandleFunc("/api/rentals/ids", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetAllRentalIDs(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/rentals/export", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.ExportRentalsCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/rentals/import", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ImportRentalsCSV(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/rentals", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		idParam := r.URL.Query().Get("id")

		switch r.Method {
		case "GET":
			if idParam != "" {
				handlers.GetRental(w, r)
			} else {
				handlers.GetRentals(w, r)
			}
		case "POST":
			handlers.CreateRental(w, r)
		case "PUT":
			handlers.UpdateRental(w, r)
		case "DELETE":
			handlers.DeleteRental(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// ========== DASHBOARD ROUTES ==========
	http.HandleFunc("/api/dashboard/stats", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetDashboardStats(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/dashboard/top-books", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetTopBooks(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/dashboard/activities", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetActivities(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	log.Println("========================================")
	log.Println("Server starting on http://localhost:8080")
	log.Println("========================================")
	log.Println("API Endpoints:")
	log.Println("  Books:")
	log.Println("    - GET    /api/books")
	log.Println("    - GET    /api/book?id=xxx")
	log.Println("    - GET    /api/books/ids")
	log.Println("    - POST   /api/books")
	log.Println("    - PUT    /api/books")
	log.Println("    - DELETE /api/books")
	log.Println("  Rentals:")
	log.Println("    - GET    /api/rentals")
	log.Println("    - GET    /api/rentals/ids")
	log.Println("    - POST   /api/rentals")
	log.Println("    - PUT    /api/rentals")
	log.Println("    - DELETE /api/rentals")
	log.Println("========================================")

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
