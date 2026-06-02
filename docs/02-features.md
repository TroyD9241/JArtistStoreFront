# Features Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document defines the feature set for the International Artist Merch Platform, organized by release phase.

> ⚠️ **MVP DECISIONS**: Features marked **MVP** are for initial validation with 3 artists. These decisions are subject to change based on user feedback and volume. Future phases are marked for subsequent releases when we have traction.

---

## Phase 1: MVP

> ⚠️ **MVP Note**: Goal is to validate artist adoption and sales with minimal viable feature set. All choices are subject to change once we have real users and revenue.

**Constraints:**
- 3 artists, 3 products each
- US, Canada, Mexico territories
- English + Japanese (UI and basic content)
- Single currency (USD) for fans, JPY settlement for artists
- Using free-tier services, upgrade when justified

---

### 1.1 Public Storefront

#### 1.1.1 Homepage
| Feature | Description | Priority |
|---|---|---|
| Featured artists | Display carousel of featured artist storefronts | MVP |
| New releases | Show recently added products across all artists | MVP |
| Popular products | Show best-selling products (aggregate) | MVP |
| Artist discovery | Search/browse artists by name or genre | MVP |
| Genre filtering | Filter artists/products by hierarchical genre (J-Music → J-Pop) | MVP |
| Category browsing | Browse products by category (Apparel, Accessories, etc.) | MVP |
| Genre tree display | Show genre hierarchy (expand/collapse parent nodes) | MVP |
| Language selector | Toggle EN/JP for system UI | MVP |
| Country selector | Select shipping destination (affects tax/shipping) | MVP |

#### 1.1.2 Artist Storefront (`/artist-name`)
| Feature | Description | Priority |
|---|---|---|
| Artist banner | Custom header image uploaded by artist | MVP |
| Artist bio | Short description, links to social media | MVP |
| Artist genre | Music genre tags with hierarchy (J-Music > J-Pop, Anime > VTuber, etc.) | MVP |
| Social links | Text links to artist social profiles | MVP |
| Merchandise catalog | Grid of artist's products | MVP |
| Fan signup | Email collection for artist updates | MVP |

**NOT MVP:** Embedded music players, tour dates, news updates, custom themes

#### 1.1.3 Product Pages
| Feature | Description | Priority |
|---|---|---|
| Product images | Primary image + gallery (up to 5) | MVP |
| Product description | Name, description, pricing (USD) | MVP |
| Product category | Assign to category (Apparel, Accessories, Music, etc.) | MVP |
| Size chart | Simple table (XS-3XL or custom per product) | MVP |
| Inventory status | Show "In Stock" / "Made to Order" (POD) | MVP |
| Add to cart | Single variant add to cart | MVP |
| Related products | Show other artist products in same category | MVP |

**NOT MVP:** Multiple variant selection (color/size combos), product reviews

#### 1.1.4 Shopping Cart
| Feature | Description | Priority |
|---|---|---|
| Cart display | Show items, quantities, prices | MVP |
| Quantity adjust | Increase/decrease item quantity | MVP |
| Remove item | Remove item from cart | MVP |
| Real-time tax | Calculate tax via TaxJar | MVP |
| Subtotal/shipping/tax/total | Price breakdown | MVP |
| Multi-artist cart | Support items from different artists | MVP |
| Fulfillment type indicator | Show "Ships in X days" or "Made to Order" | MVP |

**NOT MVP:** Promo codes, duty estimates, saved carts

> ℹ️ **Fulfillment Types**: Products can be POD (Printful/Printify), small_batch (pins/patches from manufacturers), or artist_inventory (artist ships direct). See `08-sourcing-strategy.md` for details.

#### 1.1.5 Checkout
| Feature | Description | Priority |
|---|---|---|
| Guest checkout | No account required | MVP |
| Account checkout | Optional fan account (faster repeat) | MVP |
| Address form | Shipping address collection | MVP |
| Address validation | Validate US/CA/MX addresses | MVP |
| Shipping options | Standard vs expedited (from POD provider) | MVP |
| Stripe payment | Credit card, Apple Pay, Google Pay via Stripe | MVP |
| Order confirmation | Confirmation page + email | MVP |
| Fraud prevention | Stripe Radar (built-in) | MVP |

---

### 1.2 Artist Portal

#### 1.2.1 Authentication
| Feature | Description | Priority |
|---|---|---|
| Email/password login | Standard login | MVP |
| Password reset | Email-based password reset | MVP |
| 2FA (optional) | Two-factor authentication | Future |

#### 1.2.2 Dashboard
| Feature | Description | Priority |
|---|---|---|
| Revenue overview | Total revenue, recent sales | MVP |
| Orders | List of recent orders with status | MVP |
| Units sold | Total units across products | MVP |
| Geographic distribution | Sales by country/state | MVP |
| Best sellers | Top 5 products by revenue | MVP |
| Customer growth | New fans per month | Future |

#### 1.2.3 Product Management
| Feature | Description | Priority |
|---|---|---|
| Product list | View all own products | MVP |
| Create product | Add new product (title, desc, images, price) | MVP |
| Edit product | Modify existing product | MVP |
| Archive product | Hide from storefront without deleting | MVP |
| POD provider select | Choose Printful or Printify per product | MVP |
| Launch scheduling | Set future publish date/time | Future |

#### 1.2.4 Royalty Management
| Feature | Description | Priority |
|---|---|---|
| Royalty summary | Total earned, pending, paid out | MVP |
| Revenue breakdown | Per-product, per-period breakdown | MVP |
| Download statements | Export CSV/PDF of earnings | MVP |
| Payout history | Past payouts with dates/amounts | MVP |

#### 1.2.5 Artist Profile
| Feature | Description | Priority |
|---|---|---|
| Storefront settings | Slug, banner, bio | MVP |
| Social links | Add/update social media URLs | MVP |
| Payout settings | Bank account info for JPY transfers | MVP |

---

### 1.3 Admin Portal

#### 1.3.1 Artist Management
| Feature | Description | Priority |
|---|---|---|
| Artist list | View all artists with status | MVP |
| Artist details | Full profile view | MVP |
| Artist approval | Approve/reject artist applications | MVP |
| Artist suspension | Suspend artist accounts | Future |

#### 1.3.2 Order Management
| Feature | Description | Priority |
|---|---|---|
| Order list | View all orders across artists | MVP |
| Order details | Full order with line items, status, customer | MVP |
| Order status | Track through lifecycle | MVP |
| Manual override | Force status change if needed | MVP |
| Refund processing | Issue refunds via Stripe | MVP |

#### 1.3.3 Customer Support
| Feature | Description | Priority |
|---|---|---|
| Support queue | View open support tickets | MVP |
| Ticket details | View conversation history | MVP |
| Mark resolved | Close support ticket | MVP |

---

### 1.4 Platform Features

#### 1.4.1 Internationalization
| Feature | Description | Priority |
|---|---|---|
| EN/JP UI | Full system interface in both languages | MVP |
| Currency display | Show prices in USD | MVP |
| Localized content | Artist bio/product desc (JP source → EN fallback) | MVP |

#### 1.4.2 Tax Calculation
| Feature | Description | Priority |
|---|---|---|
| US state tax | Real-time calculation via Printful (MVP) | MVP |
| Canada GST/HST | Provincial rates via Printful (MVP) | MVP |
| Mexico VAT | IVA estimation (skip for MVP) | Future |
| Tax display | Show tax line item at checkout | MVP |

> ⚠️ **MVP Note**: Using Printful's built-in tax calculation for MVP. Will add dedicated service (TaxJar/Avalara) when compliance requirements grow.

#### 1.4.3 Payment Processing
| Feature | Description | Priority |
|---|---|---|
| Stripe Checkout | Redirect to Stripe hosted page | MVP |
| Payment methods | Credit card, Apple Pay, Google Pay | MVP |
| Webhook handling | Order confirmation on payment success | MVP |
| Refund support | Partial/full refunds via admin | MVP |

---

## Phase 2: Multi-Artist Ecosystem

**Trigger:** MVP validation complete, 10+ artists onboarded

### 2.1 Enhanced Storefront

| Feature | Description |
|---|---|
| Advanced search | Filter by genre, price, artist |
| Wishlist | Fans can save products |
| Recently viewed | Product history tracking |
| Enhanced i18n | Full EN/JP/ES/KO/ZH content management |

### 2.2 Artist Tools

| Feature | Description |
|---|---|
| Sales analytics | Detailed traffic, conversion metrics |
| Email marketing | Built-in fan email (with consent) |
| Launch campaigns | Pre-launch hype tools |
| A/B testing | Test product page variants |

### 2.3 Platform Growth

| Feature | Description |
|---|---|
| Artist onboarding | Self-serve application flow |
| Product approval | Admin review of new products |
| Quality control | Flag low-quality or problematic content |

---

## Phase 3: Official North American Representation

**Trigger:** 50+ artists, proven margins, expansion capital

### 3.1 Expanded Territories

| Feature | Description |
|---|---|
| Europe fulfillment | Local EU warehouse/print partner |
| UK market | GBP pricing, Brexit compliance |
| Australia/NZ | AUD pricing, local fulfillment |

### 3.2 Label Partnerships

| Feature | Description |
|---|---|
| Multi-artist bulk onboarding | Labels manage their roster |
| Custom revenue splits | Per-label royalty configuration |
| API access | Label management API |

### 3.3 Convention Support

| Feature | Description |
|---|---|
| Event storefronts | Time-limited pop-up stores |
| Convention inventory | Pre-printed inventory management |
| On-site fulfillment | Local production at events |

---

## Phase 4: Industry Standard Platform

**Trigger:** Market leader in international artist merch

### 4.1 Premium Services

| Feature | Description |
|---|---|
| Subscription fan clubs | Recurring fan memberships |
| Exclusive releases | Limited edition drops |
| Premium packaging | Branded packaging add-on |

### 4.2 Wholesale

| Feature | Description |
|---|---|
| B2B ordering | Retailers can stock artist merch |
| Bulk pricing | Tiered wholesale pricing |
| Direct shipment | Ship to retailer, not fan |

---

## Feature Priority Matrix

| Priority | Feature | Complexity | Risk |
|---|---|---|---|
| P0 | Artist storefronts | Medium | Revenue critical |
| P0 | Checkout + Stripe | High | Payment critical |
| P0 | POD integration | High | Fulfillment critical |
| P0 | Tax calculation | Medium | Legal risk |
| P1 | Artist dashboard | Medium | Retention critical |
| P1 | Order management | Medium | Operations |
| P2 | Support ticket system | Low | Customer satisfaction |
| P2 | Multi-artist discovery | Low | Platform growth |

---

## Out of Scope (MVP + Future)

These features are explicitly NOT planned:

| Feature | Why Excluded |
|---|---|
| Mobile app | MVP validation doesn't need it |
| Marketplace SEO engine | Indexing is organic |
| Convention support | Phase 3 |
| Subscription memberships | Phase 4 |
| Complex recommendation system | No data to train on |
| Warehouse/inventory | Phase 3 |
| Multi-currency fan pricing | Settle in USD only |
| Full i18n CMS | Phase 2+ |
| Social features | Not core to commerce |

---

## Related Documents

| Document | Purpose |
|---|---|
| `01-architecture.md` | System architecture |
| `03-database-journeys.md` | Data model and user flows |
| `04-api-endpoints.md` | API endpoint specifications |
| `05-infrastructure.md` | Infrastructure setup |
| `06-third-party-integrations.md` | External service integration specs |
| `08-sourcing-strategy.md` | Manufacturing partners, fulfillment models, margin calculator |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |