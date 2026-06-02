# Architecture Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

A multi-sided marketplace connecting international musicians (primarily Japanese) to North American fans. The platform operates as a **Merchant of Record**, handling storefronts, payment collection, print-on-demand fulfillment, tax calculation, and artist royalty payouts.

---

## System Components

```
┌─────────────────────────────────────────────────────────────────────────┐
│                              PUBLIC SITE                                 │
│  ┌──────────┐  ┌──────────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │ Homepage │  │  Artist Store    │  │  Product     │  │   Checkout   │ │
│  │          │  │  /artist-name    │  │  Pages       │  │   Flow       │ │
│  └──────────┘  └──────────────────┘  └──────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                           BACKEND API (Go)                              │
│  ┌──────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │  Store   │  │   Orders     │  │  Payments    │  │  Royalty     │   │
│  │  Routes  │  │   Service    │  │   Service    │  │  Service     │   │
│  └──────────┘  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────────────────────┘
                                  │
          ┌───────────────────────┼───────────────────────┐
          ▼                       ▼                       ▼
┌─────────────────┐   ┌─────────────────┐   ┌─────────────────┐
│   Stripe        │   │   Printful      │   │   TaxJar        │
│   (Payments)   │   │   /Printify     │   │   (Tax Calc)    │
│                 │   │   (POD Fulfill) │   │                 │
└─────────────────┘   └─────────────────┘   └─────────────────┘
          │                       │                       │
          └───────────────────────┴───────────────────────┘
                                  │
                                  ▼
                    ┌─────────────────────────┐
                    │    Postgres Database    │
                    │    (Railway Managed)    │
                    └─────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        ARTIST PORTAL                                    │
│  ┌──────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │ Dashboard│  │  Products    │  │  Royalties   │  │  Payout      │   │
│  │          │  │  Management   │  │  Reports     │  │  History     │   │
│  └──────────┘  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        ADMIN PORTAL                                     │
│  ┌──────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │ Artists  │  │   Orders     │  │  Inventory   │  │  Support     │   │
│  │          │  │              │  │              │  │              │   │
│  └──────────┘  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Component Responsibilities

### 1. Public Site (React + Vite)

**Responsibilities:**
- Homepage with artist discovery
- Artist storefront pages (`/artist-slug`)
- Product catalog with images, descriptions, pricing (USD only)
- Shopping cart with real-time tax calculation
- Guest checkout via Stripe

**Boundaries:**
- Does NOT handle payment directly - redirects to Stripe Checkout
- Does NOT store sensitive customer data - Stripe handles PCI compliance
- Tax calculation is read-only from TaxJar API

### 2. Backend API (Go)

**Responsibilities:**
- Artist authentication and authorization
- Product and inventory management
- Order lifecycle management
- Payment webhook handling (Stripe)
- POD order submission (Printful/Printify)
- Royalty calculation and reporting
- Admin operations

**Boundaries:**
- Stateless (no session storage)
- JWT-based authentication
- Role-based access control (fan, artist, admin)

### 3. Database (Postgres)

**Responsibilities:**
- Artist accounts and profiles
- Product catalog with variants
- Orders and fulfillment tracking
- Royalty calculations and payout history
- Customer accounts (limited data, Stripe handles most)

**Boundaries:**
- No payment method storage (Stripe tokens only)
- Encrypted storage for artist banking details (for payouts)
- Soft deletes for GDPR compliance

### 4. Third-Party Integrations

| Service | Purpose | Data Flow |
|---|---|---|
| **Stripe** | Payment processing | Fan → Stripe → Webhook to Go backend |
| **Printful** | Print-on-demand fulfillment | Order → Printful API → Tracking |
| **Printify** | Alternative POD (artist choice) | Order → Printify API → Tracking |
| **TaxJar** | Sales tax calculation | Checkout → TaxJar → Rate lookup → Display |

---

## Data Flow Diagrams

### Checkout Flow

```
Fan                    Frontend              Backend              Stripe              POD
 │                       │                     │                    │                   │
 │  1. Add to cart       │                     │                    │                   │
 │──────────────────────>│                     │                    │                   │
 │                       │  2. Get cart items  │                    │                   │
 │                       │────────────────────>│                    │                   │
 │                       │                     │  3. Calc tax       │                   │
 │                       │                     │───────────────────>│                   │
 │                       │                     │<──────────────────│                   │
 │                       │<────────────────────│                    │                   │
 │  4. Show total+tax    │                     │                    │                   │
 │<──────────────────────│                     │                    │                   │
 │                       │  5. Create checkout │                    │                   │
 │                       │────────────────────>│                    │                   │
 │                       │                     │  6. Create Stripe  │                   │
 │                       │                     │  Session           │                   │
 │                       │                     │───────────────────>│                   │
 │                       │<────────────────────│                    │                   │
 │  7. Redirect to       │                     │                    │                   │
 │  Stripe Checkout       │                     │                    │                   │
 │<──────────────────────│                     │                    │                   │
 │                       │                     │                    │                   │
 │  8. Pay on Stripe     │                     │                    │                   │
 │─────────────────────────────────────────────>│                   │                   │
 │                       │                     │                    │                   │
 │  9. Webhook: paid     │                     │                    │                   │
 │                       │                     │<───────────────────│                   │
 │                       │                     │  10. Create order  │                   │
 │                       │                     │  in DB             │                   │
 │                       │                     │────────────────────│                   │
 │                       │                     │                    │                   │
 │                       │                     │  11. Submit to POD │                   │
 │                       │                     │────────────────────>│                   │
 │                       │                     │<────────────────────│                   │
 │                       │  12. Order confirmed │                    │                   │
 │<──────────────────────│                     │                    │                   │
```

### Artist Payout Flow

```
Artist                    Backend              Stripe              Bank
  │                         │                    │                   │
  │  1. View dashboard      │                    │                   │
  │<────────────────────────│                    │                   │
  │                         │                    │                   │
  │  2. Request payout      │                    │                   │
  │────────────────────────>│                    │                   │
  │                         │  3. Calculate      │                   │
  │                         │  royalties        │                   │
  │                         │────────────────────│                   │
  │                         │<───────────────────│                   │
  │  4. Confirm amount      │                    │                   │
  │<────────────────────────│                    │                   │
  │                         │  5. Initiate       │                   │
  │                         │  transfer         │                   │
  │                         │───────────────────>│                   │
  │                         │<───────────────────│                   │
  │  6. Transfer initiated  │                    │                   │
  │<────────────────────────│                    │                   │
```

---

## Service Boundaries

### Backend Services (Go)

```
/api/v1/
├── /auth              # Authentication endpoints
│   ├── POST /login
│   ├── POST /register
│   └── POST /refresh
│
├── /artists           # Artist portal
│   ├── GET  /profile
│   ├── PUT  /profile
│   ├── GET  /products
│   ├── POST /products
│   ├── PUT  /products/:id
│   ├── GET  /royalties
│   └── GET  /payouts
│
├── /store             # Public storefront
│   ├── GET  /artists           # List all artists
│   ├── GET  /artists/:slug     # Artist storefront
│   ├── GET  /products/:id      # Product details
│   └── GET  /cart              # Cart operations
│
├── /orders            # Order management
│   ├── POST /checkout          # Create Stripe session
│   ├── POST /webhook/stripe    # Stripe webhooks
│   ├── GET  /:id               # Order details
│   └── GET  /:id/tracking      # Shipping tracking
│
└── /admin             # Admin operations
    ├── GET  /orders
    ├── PUT  /orders/:id
    ├── GET  /artists
    └── PUT  /artists/:id
```

---

## Security Boundaries

### Authentication & Authorization

| Role | Access Level |
|---|---|
| **Fan (guest)** | Browse artists, view products, checkout |
| **Fan (account)** | Above + order history, saved addresses |
| **Artist** | Own storefront, own products, own royalties |
| **Admin** | All artists, all orders, all reports |

### Data Isolation

- Artists can ONLY access their own data
- Order data is isolated by customer consent
- API keys are scoped to specific operations
- Webhook signatures verified (Stripe)

### PCI Compliance

- **NO** credit card data stored in our DB
- Stripe handles all payment method storage
- API only receives Stripe tokenized references
- PCI scope reduced to SAQ-A

---

### Customer Privacy

- Minimal personal data stored in our DB. Only data required for checkout/records and order tracking is stored
- Stripe handles all payment method storage
- API only receives Stripe tokenized references
- PCI scope reduced to SAQ-A

## Non-Functional Requirements

### Performance
- API response time < 200ms for 95th percentile
- Frontend load time < 2s on 3G
- Image CDN with CloudFront or similar

### Availability
- Target: 99.5% uptime
- Single-region deployment (us-east-1)
- No multi-region failover for MVP

### Scalability
- Stateless API allows horizontal scaling
- Database connection pooling
- Background job processing for POD orders

---

## Environment Boundaries

```
Development     →  localhost:8080
Staging         →  staging.jartistmerch.com
Production      →  jartistmerch.com
```

---

## Related Documents

| Document | Purpose |
|---|---|
| `02-features.md` | Feature definitions and scope |
| `03-database-journeys.md` | Data model and user flows |
| `04-api-endpoints.md` | API endpoint specifications |
| `05-infrastructure.md` | Infrastructure setup |
| `06-third-party-integrations.md` | External service integration specs |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |
