# NotesAndTonic

![go](https://img.shields.io/badge/Language-Go-blue)
![Gin](https://img.shields.io/badge/Framework-Gin-blue)
![Database](https://img.shields.io/badge/Database-MySQL-orange)
![License](https://img.shields.io/badge/license-MIT-green)

A notes app made as a personal project to learn Go and the Gin framework. 

## Tech Stack

- Go
- Gin
- MySQL

## Quick Start

```bash
go mod download
mysql -u root -p < schema.sql
go run ./cmd/server
```

## Configuration

Make sure MySQL is running and update the connection string found in `main.go`:
- `User` – your MySQL username (e.g. `root`)
- `Password` – the password set during MySQL installation

The application will be available at: http://localhost:8080
