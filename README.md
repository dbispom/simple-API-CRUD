# Product API

A small Go REST API built with `gin` for managing products using a simple JSON-backed repository. 

Since the test stated to build a simplified backend API to be consumed by an item comparison feature, i opted to make a simple MVC application. Although not the latest and greatest architecture around, it seem to suit the task well, since it doesn't have any business rules to be had on this application.

Also, with the K.I.S.S. strategy in mind, i opted for working with a json file as database to simplify the setup and remove any dependency of tecnologies other than go. 

## Project Overview

This project follows a clean package structure:

- `main.go`: application entry point and DI wiring
- `router/router.go`: HTTP route definitions and middleware
- `controller/controller.go`: request handlers and input validation
- `repository/repository.go`: file-backed product persistence
- `model/model.go`: domain data structures

The repository stores products in `database.json`.

## API Design

The API exposes a standard CRUD interface for `Product` resources.

### Resource

`Product`

Fields:

- `id` (int)
- `name` (string)
- `image_url` (string)
- `description` (string)
- `price` (float64)
- `rating` (string)
- `specifications` (string)

### Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Health / root endpoint returning a welcome message |
| `GET` | `/ping` | Health check returning `pong` |
| `GET` | `/products` | Retrieve all products |
| `GET` | `/products/:id` | Retrieve a single product by ID |
| `POST` | `/products` | Create a new product |
| `PUT` | `/products/:id` | Update an existing product by ID |
| `DELETE` | `/products/:id` | Delete a product by ID |

### JSON Example

Create/Update payload:

```json
{
  "name": "Example Product",
  "image_url": "https://example.com/image.png",
  "description": "A short product description.",
  "price": 19.99,
  "rating": "4.5",
  "specifications": "Example specs"
}
```

Response body examples include the saved product with the generated `id`.

## Setup

### Requirements

- Go `1.23.3`

### Install Dependencies

```bash
go mod download
```

### Run the API

```bash
go run main.go
```

By default the server listens on `:8080`.

### Local Data Storage

The API persists product data in `database.json` in the project root.

If the file does not exist, it is created automatically when the first product is saved.

## Testing

Run the full Go test suite:

```bash
go test ./...
```

The project includes tests for:

- repository persistence behavior
- controller request handling
- root and ping routes

## Notes

- Controller tests use temporary database files so they do not depend on existing `database.json` state.
- The repository currently uses a JSON file for persistence and can be extended to support a real database later.
