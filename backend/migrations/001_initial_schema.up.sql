-- 001_initial_schema.up.sql

-- Artists table
CREATE TABLE artists (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            VARCHAR(100) UNIQUE NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    bio             TEXT,
    banner_url      VARCHAR(500),
    social_links    JSONB DEFAULT '{}',
    featured_track_url VARCHAR(500),
    featured_track_platform VARCHAR(20),
    music_platform_links JSONB DEFAULT '{}',
    source_language VARCHAR(10) DEFAULT 'en',
    pod_provider    VARCHAR(20) DEFAULT 'printful',
    payout_currency VARCHAR(3) DEFAULT 'JPY',
    payout_bank_info_encrypted TEXT,
    status          VARCHAR(20) DEFAULT 'active',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

-- Genres table (hierarchical)
CREATE TABLE genres (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id   UUID REFERENCES genres(id) ON DELETE SET NULL,
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    sort_order  INTEGER DEFAULT 0,
    created_at  TIMESTAMP DEFAULT NOW()
);

-- Artist Genres (many-to-many)
CREATE TABLE artist_genres (
    artist_id   UUID NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    genre_id    UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (artist_id, genre_id)
);

-- Categories table
CREATE TABLE categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    sort_order  INTEGER DEFAULT 0,
    created_at  TIMESTAMP DEFAULT NOW()
);

-- Products table (with fulfillment_type)
CREATE TABLE products (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id          UUID NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    category_id        UUID NOT NULL REFERENCES categories(id),
    name               VARCHAR(255) NOT NULL,
    description        TEXT,
    price_cents        INTEGER NOT NULL,
    images             JSONB DEFAULT '[]',
    size_chart         JSONB,
    fulfillment_type   VARCHAR(20) DEFAULT 'pod',
    pod_product_id     VARCHAR(255),
    pod_variant_id     VARCHAR(255),
    inventory_count    INTEGER DEFAULT 0,
    low_stock_threshold INTEGER DEFAULT 10,
    status             VARCHAR(20) DEFAULT 'draft',
    publish_at         TIMESTAMP,
    created_at         TIMESTAMP DEFAULT NOW(),
    updated_at         TIMESTAMP DEFAULT NOW()
);

-- Product Genres (many-to-many)
CREATE TABLE product_genres (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    genre_id    UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, genre_id)
);

-- Inventory Items table
CREATE TABLE inventory_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sku             VARCHAR(100) NOT NULL,
    quantity        INTEGER NOT NULL DEFAULT 0,
    unit_cost_cents INTEGER NOT NULL,
    reorder_point   INTEGER DEFAULT 10,
    manufacturer_id UUID,
    status          VARCHAR(20) DEFAULT 'active',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    UNIQUE (product_id, sku)
);

-- Manufacturers table
CREATE TABLE manufacturers (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(255) NOT NULL,
    type                VARCHAR(50) NOT NULL,
    website             VARCHAR(500),
    min_order_quantity  INTEGER NOT NULL,
    lead_time_days      INTEGER,
    contact_email       VARCHAR(255),
    notes               TEXT,
    status              VARCHAR(20) DEFAULT 'active',
    created_at          TIMESTAMP DEFAULT NOW()
);

-- Customers table
CREATE TABLE customers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255),
    first_name      VARCHAR(100),
    last_name       VARCHAR(100),
    default_address JSONB,
    status          VARCHAR(20) DEFAULT 'active',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

-- Orders table
CREATE TABLE orders (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number        VARCHAR(50) UNIQUE NOT NULL,
    customer_id         UUID REFERENCES customers(id),
    customer_email      VARCHAR(255) NOT NULL,
    status              VARCHAR(30) DEFAULT 'pending',
    subtotal_cents      INTEGER NOT NULL,
    shipping_cents      INTEGER NOT NULL,
    tax_cents           INTEGER NOT NULL,
    total_cents         INTEGER NOT NULL,
    currency            VARCHAR(3) DEFAULT 'USD',
    shipping_address    JSONB NOT NULL,
    stripe_payment_intent VARCHAR(255),
    stripe_session_id   VARCHAR(255),
    pod_order_id        VARCHAR(255),
    pod_tracking_number VARCHAR(100),
    pod_tracking_url    VARCHAR(500),
    refund_amount_cents INTEGER DEFAULT 0,
    refunded_at         TIMESTAMP,
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
);

-- Order Items table
CREATE TABLE order_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id),
    artist_id       UUID NOT NULL REFERENCES artists(id),
    quantity        INTEGER NOT NULL DEFAULT 1,
    unit_price_cents INTEGER NOT NULL,
    pod_item_id     VARCHAR(255),
    created_at      TIMESTAMP DEFAULT NOW()
);

-- Royalties table
CREATE TABLE royalties (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id           UUID NOT NULL REFERENCES artists(id),
    order_id            UUID NOT NULL REFERENCES orders(id),
    order_item_id       UUID NOT NULL REFERENCES order_items(id),
    gross_sales_cents   INTEGER NOT NULL,
    platform_fee_cents  INTEGER NOT NULL,
    net_royalty_cents   INTEGER NOT NULL,
    currency            VARCHAR(3) DEFAULT 'USD',
    exchange_rate       DECIMAL(12,6),
    payout_amount_jpy   INTEGER,
    status              VARCHAR(20) DEFAULT 'pending',
    created_at          TIMESTAMP DEFAULT NOW(),
    paid_at             TIMESTAMP
);

-- Payouts table
CREATE TABLE payouts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id       UUID NOT NULL REFERENCES artists(id),
    total_cents     INTEGER NOT NULL,
    total_jpy       INTEGER NOT NULL,
    exchange_rate   DECIMAL(12,6) NOT NULL,
    stripe_transfer_id VARCHAR(255),
    status          VARCHAR(20) DEFAULT 'pending',
    initiated_at    TIMESTAMP DEFAULT NOW(),
    completed_at    TIMESTAMP
);

-- Support Tickets table
CREATE TABLE support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID REFERENCES orders(id),
    customer_id     UUID REFERENCES customers(id),
    subject         VARCHAR(255) NOT NULL,
    status          VARCHAR(20) DEFAULT 'open',
    priority        VARCHAR(20) DEFAULT 'normal',
    assigned_to     UUID,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

-- Support Messages table
CREATE TABLE support_messages (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   UUID NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    sender_type VARCHAR(20) NOT NULL,
    sender_id   UUID,
    message     TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT NOW()
);

-- Fan Signups table
CREATE TABLE fan_signups (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id   UUID NOT NULL REFERENCES artists(id),
    email       VARCHAR(255) NOT NULL,
    status      VARCHAR(20) DEFAULT 'active',
    created_at  TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_artists_slug ON artists(slug);
CREATE INDEX idx_artists_status ON artists(status);
CREATE INDEX idx_artists_email ON artists(email);
CREATE INDEX idx_genres_slug ON genres(slug);
CREATE INDEX idx_genres_parent_id ON genres(parent_id);
CREATE INDEX idx_artist_genres_artist_id ON artist_genres(artist_id);
CREATE INDEX idx_artist_genres_genre_id ON artist_genres(genre_id);
CREATE INDEX idx_categories_slug ON categories(slug);
CREATE INDEX idx_products_artist_id ON products(artist_id);
CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_status ON products(status);
CREATE INDEX idx_products_publish_at ON products(publish_at);
CREATE INDEX idx_product_genres_product_id ON product_genres(product_id);
CREATE INDEX idx_product_genres_genre_id ON product_genres(genre_id);
CREATE INDEX idx_inventory_items_product_id ON inventory_items(product_id);
CREATE INDEX idx_inventory_items_sku ON inventory_items(sku);
CREATE INDEX idx_manufacturers_type ON manufacturers(type);
CREATE INDEX idx_manufacturers_status ON manufacturers(status);
CREATE INDEX idx_customers_email ON customers(email);
CREATE INDEX idx_orders_order_number ON orders(order_number);
CREATE INDEX idx_orders_customer_id ON orders(customer_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created_at ON orders(created_at);
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_artist_id ON order_items(artist_id);
CREATE INDEX idx_royalties_artist_id ON royalties(artist_id);
CREATE INDEX idx_royalties_status ON royalties(status);
CREATE INDEX idx_royalties_order_id ON royalties(order_id);
CREATE INDEX idx_payouts_artist_id ON payouts(artist_id);
CREATE INDEX idx_payouts_status ON payouts(status);
CREATE INDEX idx_support_tickets_status ON support_tickets(status);
CREATE INDEX idx_support_messages_ticket_id ON support_messages(ticket_id);
CREATE INDEX idx_fan_signups_artist_id ON fan_signups(artist_id);
CREATE INDEX idx_fan_signups_email ON fan_signups(email);