package models

import (
	"database/sql"
	"time"
)

type Book struct {
	ID            int64          `json:"id"`
	ISBN          string         `json:"isbn"`
	Title         string         `json:"title"`
	Author        sql.NullString `json:"-"`
	AuthorStr     string         `json:"author"`
	Publisher     sql.NullString `json:"-"`
	PublisherStr  string         `json:"publisher"`
	Year          sql.NullInt64  `json:"-"`
	YearInt       int64          `json:"year"`
	Genre         sql.NullString `json:"-"`
	GenreStr      string         `json:"genre"`
	Price         float64        `json:"price"`
	Stock         int            `json:"stock"`
	Status        sql.NullString `json:"-"`
	StatusStr     string         `json:"status"`
	IsRental      bool           `json:"is_rental"`
	ShelfLocation sql.NullString `json:"-"`
	ShelfStr      string         `json:"shelf_location"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

func (b *Book) ProcessNullFields() {
	if b.Author.Valid {
		b.AuthorStr = b.Author.String
	}
	if b.Publisher.Valid {
		b.PublisherStr = b.Publisher.String
	}
	if b.Year.Valid {
		b.YearInt = b.Year.Int64
	}
	if b.Genre.Valid {
		b.GenreStr = b.Genre.String
	}
	if b.Status.Valid {
		b.StatusStr = b.Status.String
	}
	if b.ShelfLocation.Valid {
		b.ShelfStr = b.ShelfLocation.String
	}
}

type BookInput struct {
	ISBN          string  `json:"isbn"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Publisher     string  `json:"publisher"`
	Year          int     `json:"year"`
	Genre         string  `json:"genre"`
	Price         float64 `json:"price"`
	Stock         int     `json:"stock"`
	Status        string  `json:"status"`
	IsRental      bool    `json:"is_rental"`
	ShelfLocation string  `json:"shelf_location"`
}

type BookResponse struct {
	ID            int64   `json:"id"`
	ISBN          string  `json:"isbn"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Publisher     string  `json:"publisher"`
	Year          int64   `json:"year"`
	Genre         string  `json:"genre"`
	Price         float64 `json:"price"`
	Stock         int     `json:"stock"`
	Status        string  `json:"status"`
	IsRental      bool    `json:"is_rental"`
	ShelfLocation string  `json:"shelf_location"`
}

type PaginatedResponse struct {
	Data []BookResponse `json:"data"`
	Meta Meta           `json:"meta"`
}

type Meta struct {
	Total       int `json:"total"`
	PerPage     int `json:"per_page"`
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
}
