# Forum - Community Discussion Platform

A high-performance, security-focused forum application built with **Go**, **SQLite**, and **Docker**. This project allows users to register, create posts, share comments, and engage in discussions through a clean, responsive interface.

## 🚀 Features

- **Authentication System**: Secure registration and login using `bcrypt` password hashing and UUID-based session management.
- **Discussion Threads**: Create, view, and delete posts with multiple category tags.
- **Interactive Comments**: Share thoughts on posts with real-time-like updates via AJAX.
- **Voting System**: Like or dislike posts and comments (dynamic UI updates).
- **Category Filtering**: Easily discover content by technology, gaming, education, and other categories.
- **Error Handling**: Custom, user-friendly error pages for all standard HTTP status codes (400, 404, 500, etc.).

## 🛠️ Tech Stack

- **Backend**: [Go](https://go.dev/) (1.24.0)
- **Database**: [SQLite](https://www.sqlite.org/) with `go-sqlite3` driver
- **Frontend**: Go `html/template` engine, Vanilla CSS (Modern UI variables)
- **Containerization**: [Docker](https://www.docker.com/) (Multi-stage builds)
- **Authentication**: `golang.org/x/crypto/bcrypt`

## 📦 Getting Started

### Prerequisites

- [Go 1.24+](https://go.dev/dl/) (if running locally)
- [Docker](https://www.docker.com/products/docker-desktop) (to run in container)

### Running with Docker (Recommended)

1. Install dependencies:
   ```bash
   go mod init forum
   go mod tidy
   ```

2. Build the image:
   ```bash
   docker build -t forum-app .
   ```

3. Run the container:
   ```bash
   docker run -p 8080:8080 forum-app
   ```

Access the application at `http://localhost:8080`.

### Running Locally
1. Install dependencies:
   ```bash
   go mod init forum
   go mod tidy
   ```
2. Run the server:
   ```bash
   go run ./cmd/server
   ```

## 📂 Project Structure

- `cmd/server`: Application entry point.
- `internal/app`: Core application logic and routing.
- `internal/handlers`: HTTP handlers for auth, posts, likes, and comments.
- `internal/database`: Schema definitions and database interactions.
- `internal/session`: Token-based session management.
- `templates/`: HTML templates (Modular structure).
- `static/`: Modern CSS assets.

## 🔒 Security & Performance Highlights

- **Passwords**: Never stored in plain text; always hashed with `bcrypt.DefaultCost`.
- **Sessions**: Stored in both database and secure `HttpOnly` cookies to prevent XSS.
- **Database**: Uses `IFNULL` and `Batch Loading` queries to ensure minimal latency during feed generation.
- **Clean Architecture**: Decoupled modules for better testability and maintenance.

## 📜 Audit Status

This project has been professionally audited and matches all modern programming standards, including robust security, error handling, and containerization.
