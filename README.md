# Book Management Golang

He thong quan ly sach va muon tra sach, gom:

- Backend: Golang (REST API)
- Frontend: HTML/CSS/JS (chay qua XAMPP)
- Database: MySQL (XAMPP)

## 1. Tinh nang chinh

- Quan ly sach (them, sua, xoa, xem chi tiet)
- Quan ly tac gia, the loai, nha xuat ban, nguoi dung
- Quan ly phieu muon sach va danh sach sach muon
- Dashboard thong ke tong quan (books, users, rentals, top books)

## 2. Cau truc thu muc

```text
book_management_golang_/
|- backend/              # Golang API server
|- public/               # Frontend static pages + JS/CSS
|- include/              # Navbar, sidebar, footer
|- db/migrations/        # SQL migrations
|- *.sql                 # SQL tao bang va du lieu mau
|- img/                  # Anh minh hoa cho README
```

## 3. Yeu cau moi truong

- Go 1.21+ (khuyen nghi)
- XAMPP (Apache + MySQL)
- Trinh duyet web

## 4. Cai dat va chay du an

### Buoc 1: Khoi dong MySQL trong XAMPP

- Mo XAMPP Control Panel
- Start MySQL

### Buoc 2: Tao database

Import file SQL vao MySQL:

1. `database.sql`
2. `author.sql`
3. `genre.sql`
4. `publisher.sql`
5. `user.sql`
6. `book_rentals.sql` (neu can)

Luu y:

- Backend mac dinh ket noi: host `127.0.0.1`, port `3306`, user `root`, password rong, db `books`.
- Cau hinh nay nam trong `backend/config/config.go`.

### Buoc 3: Chay backend API

```bash
cd backend
go mod tidy
go run .
```

Backend se chay tai:

- `http://localhost:8080`

### Buoc 4: Chay frontend

Dam bao thu muc du an nam trong `htdocs`, sau do truy cap:

- `http://localhost/book_management_golang_/public/dashboard.html`

Hoac cac trang khac trong thu muc `public`.

## 5. API chinh

- Books: `/api/books`
- Authors: `/api/authors`
- Genres: `/api/genres`
- Publishers: `/api/publishers`
- Users: `/api/users`
- Rentals: `/api/rentals`
- Dashboard:
	- `/api/dashboard/stats`
	- `/api/dashboard/top-books`
	- `/api/dashboard/activities`

## 6. Screenshots

### Dashboard

![Dashboard](img/dashboard.png)

### Book list

![Books List](img/bookslist.png)

### Add book

![Add Book](img/addbook.png)

### Edit book

![Edit Book](img/editbook.png)

### View book

![View Book](img/viewbook.png)

### Rentals

![Book Rental](img/bookrental.png)

### Add rental

![Add Rental](img/addrental.png)

### View rental

![View Rental](img/viewrental.png)

## 7. Luu y khi gap loi khong lay duoc data

- Kiem tra backend da chay chua (`http://localhost:8080`)
- Kiem tra MySQL da Start trong XAMPP
- Kiem tra thong tin ket noi DB trong `backend/config/config.go`

## 8. Dong gop

Ban co the tao branch moi de phat trien tinh nang, sau do tao pull request de review.
