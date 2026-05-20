# Source Asia Backend Assignment

## Tech Stack

* Go
* Gin Framework
* In-memory storage

---

# How to Run

## Install dependencies

```bash
go mod tidy
```

## Run server

```bash
go run main.go
```

Server runs on:

```text
http://localhost:8080
```

---

# Part 1 - Rate Limited API

## POST /request

Accepts requests with rate limiting.

### Request Body

```json
{
  "user_id": "sowmya",
  "payload": {
    "message": "hello"
  }
}
```

### Success Response

```json
{
  "message": "request accepted"
}
```

### Rate Limit

* Maximum 5 accepted requests per user
* Rolling 1-minute window
* Exceeding limit returns:

```json
{
  "error": "rate limit exceeded"
}
```

### Status Codes

* 201 Created
* 400 Bad Request
* 429 Too Many Requests

---

## GET /stats

Returns accepted and rejected request counts per user.

### Example Response

```json
{
  "sowmya": {
    "accepted_requests": 5,
    "rejected_requests": 1
  }
}
```

---

# Part 2 - Product Catalog API

## POST /products

Creates a product.

### Request Body

```json
{
  "name": "Widget A",
  "sku": "SKU-001",
  "image_urls": [
    "https://cdn.example.com/img1.jpg"
  ],
  "video_urls": [
    "https://cdn.example.com/demo.mp4"
  ]
}
```

### Validation Rules

* name required
* sku required
* sku must be unique
* URLs must start with http:// or https://
* maximum 20 image URLs per request
* maximum 20 video URLs per request

### Status Codes

* 201 Created
* 400 Bad Request
* 409 Conflict

---

## GET /products

Returns paginated lightweight product list.

### Query Parameters

* limit (default: 20, max: 100)
* offset (default: 0)

### Example Response

```json
[
  {
    "id": "product-id",
    "name": "Widget A",
    "sku": "SKU-001",
    "image_count": 2,
    "video_count": 1
  }
]
```

### Performance Design

### Performance Design

The list endpoint intentionally does NOT return full `image_urls` or `video_urls` arrays to avoid loading and serializing large media collections.

The product list endpoint (`GET /products`) is intentionally designed to return only lightweight metadata:

* id
* name
* sku
* image_count
* video_count

It does not return full `image_urls` or `video_urls` arrays.

This ensures the API remains efficient even when storing large numbers of media URLs (for example, 1,000 products with 10+ images each).

The full media arrays are returned only in the detail endpoint:

```bash
GET /products/{id}
```

This separation prevents unnecessary loading and serialization of large media collections for list views.



---

## GET /products/{id}

Returns complete product details including all media URLs.

---

## POST /products/{id}/media

Appends new media URLs to an existing product.

### Request Body

```json
{
  "image_urls": [
    "https://cdn.example.com/new-image.jpg"
  ]
}
```

---

# Concurrency Safety

* sync.Mutex used for rate limiter state
* sync.RWMutex used for product storage
* prevents race conditions during concurrent requests

---

# In-Memory Storage Design

## Rate Limiter

```text
map[userID][]timestamps
```

Used for rolling window request tracking.

## Product Storage

```text
map[productID]*Product
```

Additional SKU index:

```text
map[sku]productID
```

Used for fast duplicate SKU validation.

---

# Production Limitations

* In-memory only
* Data lost on restart
* Single-instance design
* No distributed rate limiting
* No persistent storage

---

# Production Improvements

For production deployment:

* PostgreSQL for persistence
* Redis for distributed rate limiting
* CDN for media delivery
* Distributed multi-instance deployment
* Structured logging and monitoring

---

# AI Tool Usage

AI tools were used for:

* architecture guidance
* API design guidance
* debugging assistance
* README drafting
