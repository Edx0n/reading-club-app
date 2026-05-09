# Reading Club API

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

## Tech Stack
- Go 1.22
- Echo v4

## Getting Started
1. `go mod tidy`
2. `go run .`

## API Reference
| Method | Endpoint | Description |
| --- | --- | --- |
| GET | /books | List all books |
| GET | /books/:id | Get specific book |
| POST | /books | Create a new book |
| DELETE | /books/:id | Delete a book |