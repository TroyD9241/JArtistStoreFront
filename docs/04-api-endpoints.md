# API Endpoints Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

RESTful API for the International Artist Merch Platform. All endpoints are prefixed with `/api/v1`. Authentication uses JWT Bearer tokens. Responses return JSON.

**Base URL:**
- Development: `http://localhost:8080/api/v1`
- Production: `https://api.jartistmerch.com/api/v1`

---

## Authentication

### POST /auth/register

Register a new artist account.

**Request:**
```json
{
  "email": "artist@example.jp",
  "password": "securePassword123!",
  "name": "Artist Name",
  "slug": "artist-name"
}
```

**Response (201):**
```json
{
  "id": "uuid",
  "email": "artist@example.jp",
  "name": "Artist Name",
  "slug": "artist-name"
}
```

---

### POST /auth/login

Authenticate and receive JWT token.

**Request:**
```json
{
  "email": "artist@example.jp",
  "password": "securePassword123!"
}
```

**Response (200):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600,
  "artist": {
    "id": "uuid",
    "name": "Artist Name",
    "slug": "artist-name",
    "role": "artist"
  }
}
```

---

### POST /auth/refresh

Refresh access token.

**Request:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response (200):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600
}
```

---

## Public Storefront

### GET /store/artists

List all active artists.

**Query Parameters:**
- `page` (int, default: 1)
- `limit` (int, default: 20, max: 50)
- `sort` (string, default: "name"): "name", "newest", "popular"
- `genre` (uuid): Filter by genre ID (includes children)
- `genre_id` (uuid): Specific genre only (no children)

**Response (200):**
```json
{
  "artists": [...],
  "genres": {
    "top_level": [
      {
        "id": "uuid",
        "name": "J-Music",
        "slug": "j-music",
        "children": [
          { "id": "uuid", "name": "J-Pop", "slug": "j-pop" },
          { "id": "uuid", "name": "J-Rock", "slug": "j-rock" }
        ]
      },
      {
        "id": "uuid",
        "name": "Anime",
        "slug": "anime",
        "children": [
          { "id": "uuid", "name": "Anisong", "slug": "anisong" },
          { "id": "uuid", "name": "VTuber", "slug": "vtuber" }
        ]
      }
    ]
  },
  "pagination": {...}
}
```

**Note:** `?genre=parent-uuid` returns artists in parent AND all children (inclusive). `?genre_id=specific-uuid` returns exact match only.

---

### GET /store/artists/:slug

Get artist storefront details.

**Response (200):**
```json
{
  "id": "uuid",
  "slug": "artist-name",
  "name": "Artist Name",
  "bio": "Artist bio text...",
  "banner_url": "https://...",
  "genres": [
    {
      "id": "uuid",
      "name": "J-Music",
      "slug": "j-music",
      "parent": null,
      "path": "J-Music"
    },
    {
      "id": "uuid",
      "name": "J-Pop",
      "slug": "j-pop",
      "parent": { "id": "uuid", "name": "J-Music" },
      "path": "J-Music > J-Pop"
    }
  ],
  "social_links": {...},
  "products": [...]
}
```

---

### GET /store/products/:id

Get product details.

**Response (200):**
```json
{
  "id": "uuid",
  "artist_id": "uuid",
  "artist_slug": "artist-name",
  "artist_name": "Artist Name",
  "name": "Product Name",
  "description": "Full product description...",
  "price_cents": 3000,
  "category": { "id": "uuid", "name": "Apparel", "slug": "apparel" },
  "genres": [
    {
      "id": "uuid",
      "name": "J-Pop",
      "slug": "j-pop",
      "path": "J-Music > J-Pop"
    }
  ],
  "images": [...],
  "size_chart": {...},
  "inventory_status": "in_stock"
}
```

---

### POST /store/signup

Fan signup for artist email list.

**Request:**
```json
{
  "artist_id": "uuid",
  "email": "fan@example.com"
}
```

**Response (201):**
```json
{
  "id": "uuid",
  "artist_id": "uuid",
  "email": "fan@example.com",
  "status": "active"
}
```

---

## Cart & Checkout

### GET /cart

Get current cart (requires cart ID from cookie or session).

**Response (200):**
```json
{
  "id": "uuid",
  "items": [
    {
      "id": "uuid",
      "product_id": "uuid",
      "artist_id": "uuid",
      "artist_name": "Artist Name",
      "product_name": "Product Name",
      "price_cents": 3000,
      "quantity": 1,
      "images": [{ "url": "https://...", "alt": "Front" }]
    }
  ],
  "subtotal_cents": 3000,
  "shipping_cents": 500,
  "tax_cents": 266,
  "tax_breakdown": {
    "jurisdiction": "CA, United States",
    "rate": 0.08875,
    "amount_cents": 266
  },
  "total_cents": 3766
}
```

---

### POST /cart/items

Add item to cart.

**Request:**
```json
{
  "product_id": "uuid",
  "quantity": 1
}
```

**Response (201):**
```json
{
  "cart_id": "uuid",
  "item": {
    "id": "uuid",
    "product_id": "uuid",
    "quantity": 1
  },
  "cart_total_items": 3
}
```

---

### PUT /cart/items/:id

Update cart item quantity.

**Request:**
```json
{
  "quantity": 2
}
```

**Response (200):**
```json
{
  "item": {
    "id": "uuid",
    "quantity": 2
  },
  "cart_total_items": 4
}
```

---

### DELETE /cart/items/:id

Remove item from cart.

**Response (204):** No content

---

### POST /cart/calculate-tax

Calculate tax for current cart with shipping address.

**Request:**
```json
{
  "shipping_address": {
    "country": "US",
    "state": "CA",
    "zip": "94102"
  }
}
```

**Response (200):**
```json
{
  "tax_cents": 266,
  "tax_breakdown": {
    "country": "US",
    "state": "CA",
    "rate": 0.08875,
    "jurisdiction": "California"
  }
}
```

---

### POST /checkout/session

Create Stripe Checkout session.

**Request:**
```json
{
  "cart_id": "uuid",
  "shipping_address": {
    "name": "Fan Name",
    "line1": "123 Main St",
    "city": "San Francisco",
    "state": "CA",
    "postal_code": "94102",
    "country": "US"
  },
  "shipping_method": "standard"
}
```

**Response (201):**
```json
{
  "session_id": "cs_test_...",
  "url": "https://checkout.stripe.com/..."
}
```

---

### POST /webhooks/stripe

Stripe webhook endpoint. Handle payment events.

**Stripe Signature verified via middleware.**

**Events handled:**
- `checkout.session.completed` → Create order, submit to POD
- `payment_intent.payment_failed` → Mark order failed
- `charge.refunded` → Process refund

**Response (200):**
```json
{
  "received": true
}
```

---

## Orders

### GET /orders/:id

Get order details (customer or admin).

**Response (200):**
```json
{
  "id": "uuid",
  "order_number": "ORD-20240602-0001",
  "status": "shipped",
  "items": [
    {
      "id": "uuid",
      "product_name": "Product Name",
      "quantity": 1,
      "unit_price_cents": 3000,
      "artist_name": "Artist Name"
    }
  ],
  "subtotal_cents": 3000,
  "shipping_cents": 500,
  "tax_cents": 266,
  "total_cents": 3766,
  "shipping_address": {
    "name": "Fan Name",
    "line1": "123 Main St",
    "city": "San Francisco",
    "state": "CA",
    "postal_code": "94102"
  },
  "tracking": {
    "number": "1Z999AA10123456784",
    "url": "https://tools.usps.com/..."
  },
  "created_at": "2024-06-02T10:30:00Z"
}
```

---

### GET /orders

List orders (customer: own orders, admin: all orders).

**Query Parameters:**
- `page` (int)
- `limit` (int)
- `status` (string): Filter by status
- `artist_id` (uuid): Filter by artist (admin only)

**Response (200):**
```json
{
  "orders": [...],
  "pagination": {...}
}
```

---

## Artist Portal

### GET /artists/me

Get current artist profile.

**Response (200):**
```json
{
  "id": "uuid",
  "email": "artist@example.jp",
  "name": "Artist Name",
  "slug": "artist-name",
  "bio": "Artist bio...",
  "banner_url": "https://...",
  "genres": [
    { "id": "uuid", "name": "J-Pop", "slug": "j-pop" }
  ],
  "social_links": {...},
  "pod_provider": "printful",
  "payout_currency": "JPY"
}
```

---

### PUT /artists/me

Update artist profile.

**Request:**
```json
{
  "name": "Updated Name",
  "bio": "Updated bio...",
  "banner_url": "https://...",
  "social_links": {
    "twitter": "https://twitter.com/..."
  },
  "genre_ids": ["uuid1", "uuid2"]
}
```

---

### GET /artists/me/products

List artist's own products.

**Response (200):**
```json
{
  "products": [
    {
      "id": "uuid",
      "name": "Product Name",
      "price_cents": 3000,
      "status": "active",
      "orders_count": 15,
      "revenue_cents": 45000
    }
  ]
}
```

---

### POST /artists/me/products

Create new product.

**Request:**
```json
{
  "name": "Product Name",
  "description": "Product description...",
  "price_cents": 3000,
  "images": ["https://..."],
  "size_chart": {
    "sizes": ["S", "M", "L", "XL"]
  },
  "pod_provider": "printful"
}
```

**Response (201):**
```json
{
  "id": "uuid",
  "name": "Product Name",
  "status": "draft",
  "pod_product_id": null,
  "message": "Product created. Publish to sync with POD."
}
```

---

### PUT /artists/me/products/:id

Update product.

**Request:** Same fields as create, all optional.

---

### POST /artists/me/products/:id/publish

Publish a draft product (sync to POD).

**Response (200):**
```json
{
  "id": "uuid",
  "status": "active",
  "pod_product_id": "prod_123",
  "pod_variant_id": "var_456"
}
```

---

### GET /artists/me/royalties

Get royalty summary.

**Query Parameters:**
- `period` (string): "month", "quarter", "year", "all"
- `start_date` (date): Filter start
- `end_date` (date): Filter end

**Response (200):**
```json
{
  "summary": {
    "gross_sales_cents": 150000,
    "platform_fee_cents": 30000,
    "net_royalty_cents": 120000,
    "pending_cents": 45000,
    "paid_cents": 75000
  },
  "breakdown": [
    {
      "period": "2024-06",
      "gross_sales_cents": 75000,
      "platform_fee_cents": 15000,
      "net_royalty_cents": 60000,
      "orders_count": 25
    }
  ]
}
```

---

### GET /artists/me/payouts

Get payout history.

**Response (200):**
```json
{
  "payouts": [
    {
      "id": "uuid",
      "total_cents": 60000,
      "total_jpy": 9000000,
      "exchange_rate": 150.0,
      "status": "completed",
      "initiated_at": "2024-06-01T00:00:00Z",
      "completed_at": "2024-06-03T00:00:00Z"
    }
  ]
}
```

---

## Admin Portal

### GET /admin/artists

List all artists (admin only).

**Query Parameters:**
- `status` (string): "active", "suspended", "terminated"
- `page`, `limit`

---

### PUT /admin/artists/:id

Update artist status (suspend, terminate).

**Request:**
```json
{
  "status": "suspended",
  "reason": "Terms of service violation"
}
```

---

### GET /admin/genres

List all genres as a tree (hierarchical).

**Response (200):**
```json
{
  "genres": [
    {
      "id": "uuid",
      "name": "J-Music",
      "slug": "j-music",
      "parent_id": null,
      "sort_order": 1,
      "children": [
        { "id": "uuid", "name": "J-Pop", "slug": "j-pop", "sort_order": 1 },
        { "id": "uuid", "name": "J-Rock", "slug": "j-rock", "sort_order": 2 }
      ]
    },
    {
      "id": "uuid",
      "name": "Anime",
      "slug": "anime",
      "parent_id": null,
      "sort_order": 2,
      "children": [...]
    }
  ]
}
```

---

### POST /admin/genres

Create new genre.

**Request:**
```json
{
  "name": "J-Hip Hop",
  "slug": "j-hip-hop",
  "parent_id": "uuid-of-j-music",  // null for top-level
  "description": "Japanese hip hop and rap",
  "sort_order": 3
}
```

---

### GET /admin/categories

List all product categories.

**Response (200):**
```json
{
  "categories": [
    { "id": "uuid", "name": "Apparel", "slug": "apparel", "product_count": 45 },
    { "id": "uuid", "name": "Accessories", "slug": "accessories", "product_count": 23 }
  ]
}
```

---

### POST /admin/categories

Create new category.

**Request:**
```json
{
  "name": "New Category",
  "description": "Category description...",
  "sort_order": 5
}
```

---

### GET /admin/orders

List all orders across artists.

**Query Parameters:**
- `status`, `artist_id`, `page`, `limit`, `date_from`, `date_to`

---

### PUT /admin/orders/:id/status

Manually update order status.

**Request:**
```json
{
  "status": "shipped",
  "tracking_number": "1Z999AA10123456784",
  "tracking_url": "https://..."
}
```

---

### POST /admin/orders/:id/refund

Process refund.

**Request:**
```json
{
  "amount_cents": 3000,
  "reason": "Item damaged in shipping"
}
```

---

### POST /admin/payouts

Initiate payout for artist.

**Request:**
```json
{
  "artist_id": "uuid"
}
```

**Response (201):**
```json
{
  "id": "uuid",
  "artist_id": "uuid",
  "total_cents": 60000,
  "total_jpy": 9000000,
  "exchange_rate": 150.0,
  "status": "processing"
}
```

---

## Support (Admin)

### GET /admin/support/tickets

List support tickets.

---

### POST /admin/support/tickets/:id/messages

Reply to support ticket.

**Request:**
```json
{
  "message": "We are investigating your issue..."
}
```

---

## Error Responses

All errors follow a consistent format:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input",
    "details": [
      { "field": "email", "message": "Must be a valid email address" }
    ]
  }
}
```

| HTTP Status | Error Code | Description |
|---|---|---|
| 400 | VALIDATION_ERROR | Invalid request body |
| 401 | UNAUTHORIZED | Missing or invalid token |
| 403 | FORBIDDEN | Insufficient permissions |
| 404 | NOT_FOUND | Resource not found |
| 409 | CONFLICT | Resource already exists |
| 422 | UNPROCESSABLE | Valid input but cannot process |
| 500 | INTERNAL_ERROR | Server error |

---

## Rate Limiting

| Endpoint | Limit |
|---|---|
| `/auth/*` | 10 requests/minute |
| `/store/*` | 100 requests/minute |
| `/cart/*` | 30 requests/minute |
| `/checkout/*` | 20 requests/minute |
| `/artists/me/*` | 60 requests/minute |

---

## Pagination

All list endpoints use cursor-free pagination:

```json
{
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 150,
    "pages": 8
  }
}
```

Query params: `?page=2&limit=20`

---

## Related Documents

| Document | Purpose |
|---|---|
| `01-architecture.md` | System architecture |
| `02-features.md` | Feature definitions and scope |
| `03-database-journeys.md` | Data model and user flows |
| `05-infrastructure.md` | Infrastructure setup |
| `06-third-party-integrations.md` | External service integration specs |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |