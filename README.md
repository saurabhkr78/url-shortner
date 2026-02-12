# URL Shortener Service

A simple, layered architecture URL shortener service written in Go using Fiber and PostgreSQL.

## Features

- **Shorten URL**: Accepts a long URL and returns a unique short code.
- **Redirection**: Redirects short codes to their original long URLs.
- **Data Persistence**: Uses PostgreSQL for robust storage.
- **Layered Architecture**: Valid separation of concerns (Handler -> Service -> Repository).

## Architecture

The project follows a standard layered clean architecture:

- **cmd/api**: Entry point of the application.
- **internal/models**: Data structures (Data Transfer Objects and Database Models).
- **internal/config**: Configuration and Database connection logic.
- **internal/handlers**: Transport layer (Fiber). Validates requests and sends responses.
- **internal/services**: Business logic layer. Handles unique code generation and checking.
- **internal/repository**: Data access layer. Executes SQL queries.

## Database Schema

The application uses a simple `urls` table:

```sql
CREATE TABLE urls (
    id SERIAL PRIMARY KEY,
    original_url TEXT NOT NULL,
    short_code VARCHAR(10) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

- `short_code` is indexed for fast lookups during redirection.

## Prerequisites

- Go 1.21+
- PostgreSQL

## Setup

1. **Clone the repository**
2. **Setup Database**
   Ensure you have a PostgreSQL database running. Create a database named `urlshortener`.
   
   ```bash
   createdb urlshortener
   ```

3. **Configure Environment**
   Update the `.env` file with your database credentials.

   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=yourpassword
   DB_NAME=urlshortener
   DB_SSLMODE=disable
   SERVER_PORT=:3000
   ```

4. **Run the Application**

   ```bash
   go run cmd/api/main.go
   ```

## Usage API

### 1. Shorten a URL

**Request:**
`POST http://localhost:3000/shorten`

```json
{
  "url": "https://www.google.com/search?q=golang+fiber"
}
```

**Response:**
```json
{
  "original_url": "https://www.google.com/search?q=golang+fiber",
  "short_code": "a1b2c3",
  "short_url": "http://localhost:3000/a1b2c3"
}
```

### 2. Access a Short URL

**Request:**
`GET http://localhost:3000/a1b2c3`

**Response:**
- Redirects to the original URL (HTTP 301).

