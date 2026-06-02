# Database & User Journeys Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document defines the database schema and user journeys for the platform. All monetary values are stored in **USD cents** (integers) to avoid floating-point precision issues. JPY settlement happens at payout time with conversion tracked separately.

---

## Database Schema

### 1. Artists Table

```sql
CREATE TABLE artists (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            VARCHAR(100) UNIQUE NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    bio             TEXT,
    banner_url      VARCHAR(500),
    social_links    JSONB DEFAULT '{}',
    source_language VARCHAR(10) DEFAULT 'en',
    pod_provider    VARCHAR(20) DEFAULT 'printful', -- 'printful' or 'printify'
    payout_currency VARCHAR(3) DEFAULT 'JPY',
    payout_bank_info_encrypted TEXT, -- Encrypted JSON
    status          VARCHAR(20) DEFAULT 'active', -- 'active', 'suspended', 'terminated'
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

| Field | Type | Notes |
|---|---|---|
| `slug` | VARCHAR(100) | URL-friendly artist identifier (`/artist-slug`) |
| `source_language` | VARCHAR(10) | Content origin (en/ja) for i18n fallback |
| `pod_provider` | VARCHAR(20) | Artist's chosen fulfillment provider |
| `payout_bank_info_encrypted` | TEXT | AES-256 encrypted, decrypted only for payout |
| `status` | VARCHAR(20) | Controls visibility and capabilities |

**Indexes:**
- `idx_artists_slug` on `slug`
- `idx_artists_status` on `status`
- `idx_artists_email` on `email`

---

### 1b. Genres Table (Hierarchical)

```sql
CREATE TABLE genres (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id   UUID REFERENCES genres(id) ON DELETE SET NULL, -- NULL for top-level
    name        VARCHAR(100) NOT NULL, -- 'J-Pop', 'Rock', 'Anime', 'Metal', etc.
    slug        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    sort_order  INTEGER DEFAULT 0,
    created_at  TIMESTAMP DEFAULT NOW()
);
```

**Hierarchical Structure (parent → child):**
```
Music Genre (top-level)
├── J-Music
│   ├── J-Pop
│   ├── J-Rock
│   └── J-Hip Hop
├── Anime
│   ├── Anisong
│   ├── Vocaloid
│   └── VTuber
├── Electronic
│   ├── EDM
│   └── Synthwave
├── Metal
│   ├── J-Metal
│   └── Symphonic Metal
├── Pop
└── Rock
    ├── Indie Rock
    └── Alternative
```

**Indexes:**
- `idx_genres_slug` on `slug`
- `idx_genres_name` on `name`
- `idx_genres_parent_id` on `parent_id`

**Example queries:**
```sql
-- Get all top-level genres
SELECT * FROM genres WHERE parent_id IS NULL ORDER BY sort_order;

-- Get children of a parent genre
SELECT * FROM genres WHERE parent_id = 'parent-uuid';

-- Get artist with full genre path (e.g., "J-Music > J-Pop")
SELECT a.*, g.name as genre_name, pg.name as parent_genre
FROM artists a
JOIN artist_genres ag ON a.id = ag.artist_id
JOIN genres g ON ag.genre_id = g.id
LEFT JOIN genres pg ON g.parent_id = pg.id;
```

---

### 1c. Artist Genres Table (Many-to-Many)

```sql
CREATE TABLE artist_genres (
    artist_id   UUID NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    genre_id    UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (artist_id, genre_id)
);
```

Artists can be linked to any genre level (parent or leaf). Example: An artist could be tagged "J-Music" (parent) or "J-Pop" (specific child).

**Indexes:**
- `idx_artist_genres_artist_id` on `artist_id`
- `idx_artist_genres_genre_id` on `genre_id`

---

### 1d. Categories Table

```sql
CREATE TABLE categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL, -- 'Apparel', 'Accessories', 'Music', 'Home Goods'
    slug        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    sort_order  INTEGER DEFAULT 0,
    created_at  TIMESTAMP DEFAULT NOW()
);
```

**Initial seed data:**
- Apparel (T-shirts, hoodies, jackets)
- Accessories (Bags, pins, stickers)
- Music (CDs, vinyl, digital)
- Home Goods (Posters, art prints, decor)

**Indexes:**
- `idx_categories_slug` on `slug`
- `idx_categories_sort_order` on `sort_order`

---

### 2. Products Table

```sql
CREATE TABLE products (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id       UUID NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    category_id     UUID NOT NULL REFERENCES categories(id),
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    price_cents     INTEGER NOT NULL, -- USD cents
    images          JSONB DEFAULT '[]', -- Array of image URLs
    size_chart      JSONB, -- { "sizes": ["XS","S","M","L","XL","2XL","3XL"] }
    fulfillment_type VARCHAR(20) DEFAULT 'pod', -- 'pod', 'small_batch', 'artist_inventory'
    pod_product_id  VARCHAR(255), -- External ID from Printful/Printify
    pod_variant_id  VARCHAR(255), -- Specific variant ID
    inventory_count  INTEGER DEFAULT 0, -- For small_batch/artist_inventory
    low_stock_threshold INTEGER DEFAULT 10, -- Alert threshold
    status          VARCHAR(20) DEFAULT 'draft', -- 'draft', 'active', 'archived'
    publish_at      TIMESTAMP, -- Scheduled publish time
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

| Field | Type | Notes |
|---|---|---|
| `price_cents` | INTEGER | USD in cents, no decimals |
| `images` | JSONB | Array of `{ url: string, alt: string }` |
| `fulfillment_type` | VARCHAR(20) | POD vs small_batch vs artist_inventory |
| `pod_product_id` | VARCHAR(255) | Sync with Printful/Printify catalog |
| `inventory_count` | INTEGER | Current stock (small_batch/artist_inventory only) |
| `low_stock_threshold` | INTEGER | Alert when below this count |
| `status` | VARCHAR(20) | Draft products not visible to fans |
| `category_id` | UUID | Links to categories table |

**Fulfillment Type Reference:**
- `pod` - Printful/Printify, ships direct to fan (no inventory needed)
- `small_batch` - Pins/patches/stickers, we hold inventory
- `artist_inventory` - Artist holds stock, ships direct or via 3PL

See `08-sourcing-strategy.md` for detailed fulfillment model documentation.

**Indexes:**
- `idx_products_artist_id` on `artist_id`
- `idx_products_category_id` on `category_id`
- `idx_products_status` on `status`
- `idx_products_publish_at` on `publish_at`

---

### 2b. Product Genres Table (Many-to-Many)

```sql
CREATE TABLE product_genres (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    genre_id    UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, genre_id)
);
```

Products can be tagged with multiple genres (e.g., a shirt featuring anime art could be "Anime" + "VTuber").

**Indexes:**
- `idx_product_genres_product_id` on `product_id`
- `idx_product_genres_genre_id` on `genre_id`

---

### 2c. Inventory Items Table (Small Batch / Artist Inventory)

```sql
CREATE TABLE inventory_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sku             VARCHAR(100) NOT NULL, -- Internal SKU for tracking
    quantity        INTEGER NOT NULL DEFAULT 0, -- Current stock
    unit_cost_cents INTEGER NOT NULL, -- Cost per unit from manufacturer
    reorder_point   INTEGER DEFAULT 10, -- When to reorder
    manufacturer_id  UUID REFERENCES manufacturers(id),
    status          VARCHAR(20) DEFAULT 'active', -- 'active', 'discontinued'
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    UNIQUE (product_id, sku)
);
```

| Field | Type | Notes |
|---|---|---|
| `product_id` | UUID | Links to products table |
| `sku` | VARCHAR(100) | Internal tracking, can be manufacturer SKU |
| `quantity` | INTEGER | Current stock count |
| `unit_cost_cents` | INTEGER | Our cost from manufacturer |
| `reorder_point` | INTEGER | Alert threshold for reordering |
| `manufacturer_id` | UUID | Links to manufacturers table |

**Indexes:**
- `idx_inventory_items_product_id` on `product_id`
- `idx_inventory_items_sku` on `sku`

---

### 2d. Manufacturers Table

```sql
CREATE TABLE manufacturers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL, -- 'Stadri Emblems', 'Ninja Patches'
    type            VARCHAR(50) NOT NULL, -- 'enamel_pins', 'patches', 'stickers', 'apparel'
    website         VARCHAR(500),
    min_order_quantity INTEGER NOT NULL,
    lead_time_days  INTEGER, -- Typical production time
    contact_email   VARCHAR(255),
    notes           TEXT,
    status          VARCHAR(20) DEFAULT 'active', -- 'active', 'inactive'
    created_at      TIMESTAMP DEFAULT NOW()
);
```

**Initial seed data:**
| Name | Type | MOQ | Lead Time |
|---|---|---|---|
| Stadri Emblems | enamel_pins | 25 | 14-21 days |
| Ninja Patches | patches | 10 | 5-7 days |
| Ninja Patches | stickers | 50 | 3-5 days |
| Sticker Mule | stickers | 10 | 4 days |
| 1&9 Apparel | apparel | 50 | 28-42 days |

**Indexes:**
- `idx_manufacturers_type` on `type`
- `idx_manufacturers_status` on `status`

---

### 3. Customers Table

```sql
CREATE TABLE customers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255), -- NULL for guest checkout
    first_name      VARCHAR(100),
    last_name       VARCHAR(100),
    default_address JSONB, -- Default shipping address
    status          VARCHAR(20) DEFAULT 'active',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

| Field | Type | Notes |
|---|---|---|
| `password_hash` | VARCHAR(255) | NULL allows guest checkout |
| `default_address` | JSONB | Cached for faster checkout |

**Indexes:**
- `idx_customers_email` on `email`

---

### 4. Orders Table

```sql
CREATE TABLE orders (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number        VARCHAR(50) UNIQUE NOT NULL, -- Human-readable: ORD-20240602-XXXX
    customer_id         UUID REFERENCES customers(id),
    customer_email      VARCHAR(255) NOT NULL, -- Copied for guest orders
    status              VARCHAR(30) DEFAULT 'pending', -- See order lifecycle below
    subtotal_cents      INTEGER NOT NULL, -- Product total
    shipping_cents      INTEGER NOT NULL,
    tax_cents           INTEGER NOT NULL,
    total_cents         INTEGER NOT NULL, -- subtotal + shipping + tax
    currency            VARCHAR(3) DEFAULT 'USD',
    shipping_address    JSONB NOT NULL, -- Full address for shipping
    stripe_payment_intent VARCHAR(255), -- Stripe PaymentIntent ID
    stripe_session_id   VARCHAR(255), -- Stripe Checkout Session ID
    pod_order_id        VARCHAR(255), -- External order ID from POD provider
    pod_tracking_number VARCHAR(100),
    pod_tracking_url    VARCHAR(500),
    refund_amount_cents INTEGER DEFAULT 0,
    refunded_at         TIMESTAMP,
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
);
```

**Order Status Lifecycle:**
```
pending → paid → processing → shipped → delivered
                ↓           ↓
             cancelled   failed
```

| Status | Description |
|---|---|
| `pending` | Order created, awaiting payment |
| `paid` | Payment confirmed, not yet sent to POD |
| `processing` | Sent to POD provider, being fulfilled |
| `shipped` | In transit to customer |
| `delivered` | Confirmed delivered |
| `cancelled` | Cancelled before fulfillment |
| `failed` | POD provider rejected or payment failed |

**Indexes:**
- `idx_orders_order_number` on `order_number`
- `idx_orders_customer_id` on `customer_id`
- `idx_orders_status` on `status`
- `idx_orders_created_at` on `created_at`

---

### 5. Order Items Table

```sql
CREATE TABLE order_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id),
    artist_id       UUID NOT NULL REFERENCES artists(id),
    quantity        INTEGER NOT NULL DEFAULT 1,
    unit_price_cents INTEGER NOT NULL, -- Price at time of order
    pod_item_id     VARCHAR(255), -- Line item in POD order
    created_at      TIMESTAMP DEFAULT NOW()
);
```

| Field | Type | Notes |
|---|---|---|
| `unit_price_cents` | INTEGER | Locked at order time, never changes |
| `artist_id` | UUID | Denormalized for royalty calculation |

**Indexes:**
- `idx_order_items_order_id` on `order_id`
- `idx_order_items_artist_id` on `artist_id`

---

### 6. Royalties Table

```sql
CREATE TABLE royalties (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id           UUID NOT NULL REFERENCES artists(id),
    order_id            UUID NOT NULL REFERENCES orders(id),
    order_item_id       UUID NOT NULL REFERENCES order_items(id),
    gross_sales_cents   INTEGER NOT NULL, -- Artist's portion of sales
    platform_fee_cents  INTEGER NOT NULL, -- Platform's cut
    net_royalty_cents   INTEGER NOT NULL, -- gross - platform_fee
    currency            VARCHAR(3) DEFAULT 'USD',
    exchange_rate       DECIMAL(12,6), -- USD to JPY at payout time
    payout_amount_jpy   INTEGER, -- Final JPY amount (calculated at payout)
    status              VARCHAR(20) DEFAULT 'pending', -- 'pending', 'approved', 'paid'
    created_at          TIMESTAMP DEFAULT NOW(),
    paid_at             TIMESTAMP
);
```

| Field | Type | Notes |
|---|---|---|
| `gross_sales_cents` | INTEGER | Artist revenue from this order item |
| `platform_fee_cents` | INTEGER | Platform's percentage (15%) |
| `exchange_rate` | DECIMAL(12,6) | Locked when payout is initiated |
| `payout_amount_jpy` | INTEGER | Final amount sent to artist |

**Indexes:**
- `idx_royalties_artist_id` on `artist_id`
- `idx_royalties_status` on `status`
- `idx_royalties_order_id` on `order_id`

---

### 7. Payouts Table

```sql
CREATE TABLE payouts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id       UUID NOT NULL REFERENCES artists(id),
    total_cents     INTEGER NOT NULL, -- USD cents
    total_jpy       INTEGER NOT NULL, -- Final payout in JPY
    exchange_rate   DECIMAL(12,6) NOT NULL,
    stripe_transfer_id VARCHAR(255), -- Stripe Payout ID
    status          VARCHAR(20) DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'failed'
    initiated_at    TIMESTAMP DEFAULT NOW(),
    completed_at    TIMESTAMP
);
```

**Indexes:**
- `idx_payouts_artist_id` on `artist_id`
- `idx_payouts_status` on `status`

---

### 8. Support Tickets Table

```sql
CREATE TABLE support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID REFERENCES orders(id),
    customer_id     UUID REFERENCES customers(id),
    subject         VARCHAR(255) NOT NULL,
    status          VARCHAR(20) DEFAULT 'open', -- 'open', 'in_progress', 'resolved', 'closed'
    priority        VARCHAR(20) DEFAULT 'normal', -- 'low', 'normal', 'high', 'urgent'
    assigned_to     UUID, -- Admin user ID
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);
```

**Indexes:**
- `idx_support_tickets_status` on `status`

---

### 9. Support Messages Table

```sql
CREATE TABLE support_messages (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   UUID NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    sender_type VARCHAR(20) NOT NULL, -- 'customer', 'support', 'system'
    sender_id   UUID, -- customer_id or admin user ID
    message     TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT NOW()
);
```

**Indexes:**
- `idx_support_messages_ticket_id` on `ticket_id`

---

### 10. Fan Signups Table (Email Collection)

```sql
CREATE TABLE fan_signups (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id   UUID NOT NULL REFERENCES artists(id),
    email       VARCHAR(255) NOT NULL,
    status      VARCHAR(20) DEFAULT 'active', -- 'active', 'unsubscribed'
    created_at  TIMESTAMP DEFAULT NOW()
);
```

**Indexes:**
- `idx_fan_signups_artist_id` on `artist_id`
- `idx_fan_signups_email` on `email`

---

## Entity Relationship Diagram

```
┌─────────────┐       ┌─────────────┐       ┌─────────────┐
│   genres    │       │  products   │       │ categories  │
│             │       │             │       │             │
│  id         │       │  artist_id  │       │  id         │
│  name       │       │  category_id│       │  name       │
│  slug       │       └─────────────┘       └─────────────┘
└─────────────┘              │
      │                      │
      │              ┌───────┴───────┐
      │              │               │
      ▼              ▼               ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   artists   │ │   products   │ │  products   │
│             │ │  (cont.)     │ │  (genres)   │
│  id         │ │             │ │             │
│  slug       │ │  artist_id  │ │  product_id │
│  email      │ │  price_cents│ │  genre_id   │
│  pod_provider│ └─────────────┘ └─────────────┘
└─────────────┘
      │                      │
      │              ┌───────┴───────┐
      │              │               │
      ▼              ▼               ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│ royalties   │ │ order_items │ │ fan_signups │
│             │ │             │ │             │
│ artist_id   │ │ order_id    │ │ artist_id   │
│ order_item_id│ │ product_id  │ │ email       │
└─────────────┘ │ artist_id   │ └─────────────┘
      │         └─────────────┘
      │               │
      │               ▼
      │         ┌─────────────┐       ┌─────────────┐
      │         │   orders    │       │  customers  │
      │         │             │──────<│             │
      │         │ customer_id │       │  id         │
      │         │ status      │       │  email      │
      └────────>│ total_cents │       └─────────────┘
                └─────────────┘
                        │
                        ▼
                ┌─────────────┐
                │   payouts   │
                │             │
                │ artist_id   │
                │ total_cents │
                │ status      │
                └─────────────┘
```

---

## User Journeys

### Journey 1: Fan Buys a Product

```
1. Fan visits homepage
   → Sees featured artists, new releases

2. Fan clicks artist storefront (/artist-slug)
   → Browses artist's products

3. Fan clicks product page
   → Views images, description, size chart
   → Adds to cart

4. Fan goes to cart
   → Adjusts quantities
   → Sees tax calculated in real-time (TaxJar)
   → Sees shipping estimate

5. Fan clicks checkout
   → Option: Guest checkout OR login

6. Fan enters shipping address
   → Address validated

7. Fan selects shipping speed
   → Standard (slower, cheaper) vs Expedited

8. Fan pays via Stripe
   → Credit card / Apple Pay / Google Pay
   → Redirects to Stripe hosted checkout

9. Payment succeeds
   → Stripe webhook fires
   → Order created in DB (status: paid)
   → Order submitted to POD provider
   → Order status: processing

10. POD fulfills order
    → Tracking number added
    → Order status: shipped

11. Fan receives package
    → (Manual or tracking update)
    → Order status: delivered

12. Fan can view order history in account
```

---

### Journey 2: Artist Manages Storefront

```
1. Artist logs into portal (/login)
   → Email + password
   → JWT issued

2. Artist views dashboard
   → Revenue, orders, best sellers

3. Artist adds new product
   → Enter name, description
   → Upload images
   → Set price (USD)
   → Choose POD provider (Printful vs Printify)
   → Set size chart

4. Artist publishes product
   → Product status: active
   → Visible on storefront

5. Fan orders product
   → Order created
   → Artist sees new order in dashboard

6. Product ships
   → Artist sees tracking number

7. At end of period, artist requests payout
   → Royalty summary calculated
   → Approved by admin
   → Initiated via Stripe

8. Payout arrives in artist's Japanese bank
   → Payout status: completed
```

---

### Journey 3: Artist Terminates Contract

```
1. Artist contacts support (or admin) to terminate
   → Support creates ticket

2. Admin reviews pending orders
   → No active orders in flight? Proceed.

3. Admin sets artist status to 'terminated'
   → Storefront hidden immediately
   → Products hidden immediately
   → No new orders accepted

4. Admin waits for all existing orders to complete
   → All orders delivered OR refunded

5. Admin calculates final royalty payout
   → All royalties approved

6. Admin initiates final payout
   → Final transfer to artist

7. Artist receives final payment
   → Account marked 'closed'
```

---

### Journey 4: Customer Support Ticket

```
1. Fan has issue with order
   → Clicks "Support" link
   → Submits ticket with order number

2. Admin sees ticket in admin portal
   → Assigns to support staff

3. Support staff responds to ticket
   → Adds message to conversation
   → Fan receives email notification

4. Issue resolved
   → Support marks ticket 'resolved'
   → Fan gets satisfaction survey (optional)

5. Ticket closed
   → Archived for record
```

---

### Journey 5: Tax Calculation at Checkout

```
1. Fan adds items to cart

2. Backend receives cart update
   → Cart items with shipping address

3. Backend calls TaxJar API
   → POST /v2/taxes
   → Body: { destination: address, shipping: amount }

4. TaxJar returns tax rate + amount
   → US: state + local rate combined
   → Canada: GST/HST by province

5. Frontend displays breakdown
   → Subtotal: $50.00
   → Shipping: $5.00
   → Tax (CA 8.875%): $4.44
   → Total: $59.44

6. Fan completes checkout
   → Tax collected with payment
   → Stored in order record

7. Platform remits tax quarterly
   → Via TaxJar AutoFile (optional) OR manual filing
   → Based on nexus thresholds
```

---

### Journey 6: POD Order Flow

```
1. Order paid via Stripe
   → Webhook received

2. Backend creates order in DB
   → Status: paid

3. Backend submits order to POD provider
   → POST /orders (Printful API)
   → Includes: recipient address, line items, product IDs

4. POD provider confirms receipt
   → Returns: external_order_id

5. Backend updates order
   → pod_order_id stored
   → Status: processing

6. POD prints and ships
   → Webhook: order shipped
   → Tracking number + URL provided

7. Backend updates order
   → tracking_number + tracking_url
   → Status: shipped

8. Fan receives package
   → (Tracking shows delivered OR fan confirms)
   → Status: delivered
```

---

### Journey 7: Small Batch Inventory Fulfillment

```
1. Artist creates product with fulfillment_type = 'small_batch'
   → Selects manufacturer (e.g., Stadri for enamel pins)
   → Sets inventory_count when stock arrives

2. Platform orders batch from manufacturer
   → Tracks shipment arrival
   → Updates inventory_count when received

3. Fan orders product
   → Order paid via Stripe
   → Webhook received

4. Backend checks inventory
   → Sufficient stock? Reserve units, decrement inventory_count
   → Insufficient stock? Flag for artist, allow backorder

5. Backend submits to 3PL or ships direct
   → For MVP: manual fulfillment, ship from storage

6. Order ships
   → Tracking number added to order
   → Status: shipped

7. Inventory updated
   → inventory_count decremented
   → If below reorder_point, alert artist
```

---

### Journey 8: Artist Inventory Fulfillment (Physical Media)

```
1. Artist has existing CDs/vinyl stock
   → Ships inventory to our 3PL warehouse
   → 3PL counts and confirms receipt

2. Platform updates inventory
   → product.inventory_count increased
   → Artist notified of stock level

3. Fan orders physical media
   → Order paid via Stripe
   → Webhook received

4. Backend routes to 3PL
   → 3PL picks, packs, ships

5. Order ships
   → Tracking number added
   → Status: shipped

6. Royalty calculated
   → Platform fee deducted
   → Artist credited for net (minus manufacturing cost if applicable)
```

---

## Migration Strategy

### Phase 1: Core Tables (MVP)

```sql
-- Artists, Products, Customers, Orders, Order Items
-- Minimal indexes for fast iteration
```

### Phase 2: Royalty System

```sql
-- Royalties, Payouts tables
-- Add after MVP validates artist adoption
```

### Phase 3: Support System

```sql
-- Support Tickets, Support Messages
-- Add when support volume warrants it
```

---

## Related Documents

| Document | Purpose |
|---|---|
| `01-architecture.md` | System architecture |
| `02-features.md` | Feature definitions and scope |
| `04-api-endpoints.md` | API endpoint specifications |
| `05-infrastructure.md` | Infrastructure setup |
| `06-third-party-integrations.md` | External service integration specs |
| `08-sourcing-strategy.md` | Manufacturing partners, fulfillment models, margin calculator |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |
| 2026-06-02 | 0.2 | Added genres, categories, product categories tracking |
| 2026-06-02 | 0.3 | Added fulfillment_type, inventory_items, manufacturers tables |