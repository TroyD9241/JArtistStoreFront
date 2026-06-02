# Project Specification

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Planning - Pre-Implementation

---

## Purpose

This document serves as the **single source of truth** for the International Artist Merch Platform project. It provides a high-level overview and links to detailed documents for each domain.

> **IMPORTANT**: This document should be **updated regularly** as decisions change, implementations progress, or requirements evolve. Every significant project decision should be reflected here and linked to the relevant detailed document.

---

## Project Overview

### Mission

Enable overseas artists (primarily Japanese musicians) to monetize North American fanbases through localized storefronts, print-on-demand fulfillment, customer support, and merchandising—without building their own foreign infrastructure.

### Core Value Proposition

- **For Artists**: "We become your North American merch operation"
- **For Fans**: "Official merch with local shipping, local support, faster delivery"

### Target Market

| Tier | Audience |
|---|---|
| **Primary** | Independent Japanese musicians, Small label artists |
| **Secondary** | VTubers, Game composers, Internet musicians, Anime-adjacent artists |

---

## Key Decisions (Locked)

| Decision | Resolution | Document |
|---|---|---|
| **Merchant of Record** | Platform takes full accountability for US/CA tax compliance | [`06-third-party-integrations.md`](06-third-party-integrations.md) |
| **POD Provider** | Printful (quality) + Printify (cost) - artist chooses | [`06-third-party-integrations.md`](06-third-party-integrations.md) |
| **Currency Model** | USD pricing for fans, JPY settlement for artists at payout | [`03-database-journeys.md`](03-database-journeys.md) |
| **Exchange Rate** | Artist bears risk, conversion at payout time | [`03-database-journeys.md`](03-database-journeys.md) |
| **Tax Service** | Third-party (TaxJar) integrated from day one | [`06-third-party-integrations.md`](06-third-party-integrations.md) |
| **Support Model** | Platform handles fan support, artist notification triggers | [`02-features.md`](02-features.md) |
| **Termination** | Artist free to terminate after orders settle | [`02-features.md`](02-features.md) |

---

## Tech Stack

| Layer | Technology | Notes |
|---|---|---|
| **Frontend** | React + Vite (TypeScript) | Modern, fast, easy to hire |
| **Backend** | Go (Gin or Echo) | Financial services, single binary |
| **Database** | Postgres (Railway managed) | ACID compliance, reliable |
| **Payments** | Stripe | Full Japan + US/CA/MX support |
| **POD** | Printful + Printify | Artist's choice |
| **Tax** | TaxJar or Avalara | Third-party integrated |
| **Hosting** | Railway | Managed Postgres + hosting |

See: [`05-infrastructure.md`](05-infrastructure.md)

---

## Document Index

| Document | Purpose | Last Updated |
|---|---|---|
| [`01-architecture.md`](01-architecture.md) | System design, components, data flow | 2026-06-02 |
| [`02-features.md`](02-features.md) | Feature definitions, MVP scope, future roadmap | 2026-06-02 |
| [`03-database-journeys.md`](03-database-journeys.md) | Database schema, user journeys | 2026-06-02 |
| [`04-api-endpoints.md`](04-api-endpoints.md) | REST API design, request/response specs | 2026-06-02 |
| [`05-infrastructure.md`](05-infrastructure.md) | Infrastructure setup, deployment, costs | 2026-06-02 |
| [`06-third-party-integrations.md`](06-third-party-integrations.md) | Stripe, POD, TaxJar integration specs | 2026-06-02 |
| [`07-development-standards.md`](07-development-standards.md) | Git workflow, testing, TDD, error handling, mobile | 2026-06-02 |
| [`08-sourcing-strategy.md`](08-sourcing-strategy.md) | Manufacturing partners, fulfillment models, margin calculator | 2026-06-02 |

---

## MVP Scope

**Goal:** Validate artist adoption and sales with minimal viable feature set.

### Constraints
- 3 artists, 3 products each
- US, Canada, Mexico territories only
- English + Japanese (UI only)
- USD-only pricing

### MVP Features

| Category | Feature | Priority |
|---|---|---|
| **Storefront** | Artist storefronts (`/artist-name`) | P0 |
| **Storefront** | Product catalog per artist | P0 |
| **Storefront** | Genre filtering (hierarchical: J-Music → J-Pop) | P0 |
| **Storefront** | Category browsing (Apparel, Accessories, Music, Home Goods) | P0 |
| **Checkout** | Shopping cart + checkout via Stripe | P0 |
| **Payments** | Stripe payment processing | P0 |
| **Fulfillment** | POD integration (Printful or Printify) | P0 |
| **Tax** | Real-time tax calculation (TaxJar) | P0 |
| **Music Promotion** | Featured track (Spotify/YouTube embed) + music platform links | P1 |
| **Artist Portal** | Dashboard + product management | P1 |
| **Admin** | Order management + support | P1 |

### NOT MVP
- Multi-currency fan pricing
- Full i18n CMS (EN/JP machine translate for content)
- Promotional codes, duty estimates
- Warehouse, convention support
- Mobile app, subscriptions

See: [`02-features.md`](02-features.md) for full feature list.

---

## Data Model Summary

### Core Entities

```
artists          → products              → orders
    │                  │                    │
    │                  │                    ▼
    │                  │              order_items
    │                  │                    │
    ▼                  ▼                    ▼
royalties      fan_signups           customers
```

### Key Design Decisions

- **Money**: All amounts in USD cents (integers), no floating point
- **JPY Settlement**: Conversion at payout, rate stored per payout
- **PII**: Minimized, Stripe handles payment data
- **Encryption**: Bank info encrypted at rest (AES-256-GCM)

See: [`03-database-journeys.md`](03-database-journeys.md)

---

## API Summary

### Endpoint Groups

| Prefix | Purpose | Auth |
|---|---|---|
| `/api/v1/auth/*` | Authentication (register, login, refresh) | Public |
| `/api/v1/store/*` | Public storefront (artists, products, cart) | Public |
| `/api/v1/checkout/*` | Checkout sessions, Stripe webhooks | Public (webhook) |
| `/api/v1/orders/*` | Order details (customer or admin) | Customer/Admin |
| `/api/v1/artists/me/*` | Artist portal (profile, products, royalties) | Artist |
| `/api/v1/admin/*` | Admin operations | Admin |

See: [`04-api-endpoints.md`](04-api-endpoints.md)

---

## Third-Party Integrations

| Service | Purpose | Critical |
|---|---|---|
| **Stripe** | Payment processing | ✅ Yes |
| **Printful** | Print-on-demand fulfillment (quality) | ✅ Yes |
| **Printify** | Alternative POD (cost) | No (optional) |
| **TaxJar** | Sales tax calculation | ✅ Yes |
| **AWS S3** | File storage (product images) | ✅ Yes |
| **AWS CloudFront** | CDN for static assets | No (optional) |
| **Stadri Emblems** | Enamel pins manufacturing | No (optional) |
| **Ninja Patches** | Patches, stickers manufacturing | No (optional) |
| **1&9 Apparel** | Custom apparel manufacturing | No (optional) |

See: [`06-third-party-integrations.md`](06-third-party-integrations.md) and [`08-sourcing-strategy.md`](08-sourcing-strategy.md)

---

## User Journeys

| Journey | Description |
|---|---|
| **Fan Purchase** | Browse → Add to cart → Checkout → Pay → Track → Receive |
| **Artist Management** | Login → Dashboard → Manage products → View royalties → Receive payout |
| **Artist Termination** | Request → Admin review → Orders complete → Final payout → Account closed |
| **Support Ticket** | Fan submits → Admin assigns → Response → Resolution → Close |

See: [`03-database-journeys.md`](03-database-journeys.md)

---

## Order Lifecycle

```
pending → paid → processing → shipped → delivered
                ↓           ↓
             cancelled   failed
```

| Status | Trigger |
|---|---|
| `pending` | Order created, awaiting payment |
| `paid` | Payment confirmed via Stripe webhook |
| `processing` | Sent to POD provider |
| `shipped` | POD provides tracking number |
| `delivered` | Package marked received |
| `cancelled` | Cancelled before fulfillment |
| `failed` | POD rejected or payment failed |

---

## Cost Structure

| Category | Monthly Cost (MVP) |
|---|---|
| Railway (Backend + Frontend + DB) | ~$15 |
| AWS S3 + CloudFront | ~$7 |
| Stripe | 2.9% + 30¢ per transaction |
| TaxJar | ~$50/month |
| Printful/Printify | Per-order cost |

**Total fixed**: ~$72/month + transaction fees

See: [`05-infrastructure.md`](05-infrastructure.md)

---

## Sourcing Strategy

### Fulfillment Types

| Type | Description | Products | Inventory |
|---|---|---|---|
| **POD** | Print-on-demand, ships direct | Apparel, mugs, prints, accessories | None needed |
| **small_batch** | We hold inventory | Enamel pins, patches, stickers | 50-100 units |
| **artist_inventory** | Artist holds stock | CDs, vinyl, handmade | Artist manages |

### Affordable US Manufacturers

| Partner | Products | MOQ | Cost/Unit |
|---|---|---|---|
| **Stadri Emblems** | Enamel pins | 25 | $2.50-4.00 |
| **Ninja Patches** | Patches, stickers | 10-50 | $0.22-3.00 |
| **Sticker Mule** | Acrylic pins, stickers | 10 | $1.90+ |
| **1&9 Apparel** | T-shirts, hoodies | 50 | $1.50-4.50 |
| **Printful** | POD apparel/accessories | 1 | $3-15/product |

### Margin Examples

**Enamel Pin (1.25" soft enamel, 100 qty)**
- Cost: $2.50/pin + shipping
- Sell: $10-15
- Platform fee (15%): $1.50-2.25
- Stripe fee (2.9% + 30¢): ~$0.60
- Artist receives: ~$5.50-8.50
- Platform margin: ~$1.00-2.00/pin

### Physical Media (NOT MVP)

| Item | Problem |
|---|---|
| **Vinyl Records** | $8-16/unit at 100qty (500+ to get to $5) |
| **CDs** | $2-4/unit at 100qty (1000+ to get to $0.80) |
| **Figures** | Molds cost $500-2000+ upfront |

Artists with existing inventory can dropship via our 3PL. We do NOT buy stock of expensive items.

See: [`08-sourcing-strategy.md`](08-sourcing-strategy.md)

---

## Open Questions

| Question | Status | Notes |
|---|---|---|
| Platform fee percentage | ✅ **15%** | MVP rate. Subject to change as platform scales. |
| Payout threshold | ✅ **None** | Artists receive everything. May add minimum for cost efficiency later. |
| Address validation | ✅ **Google Places** | Free tier. Upgrade to paid validation if volume warrants. |
| Image upload | ✅ **Backend proxy** | MVP approach. May migrate to S3 direct upload later. |
| Email service | ✅ **SendGrid free tier** | 100/day limit. Upgrade when sending volume increases. |
| Tax calculation | ✅ **Printful built-in** | MVP solution. Upgrade to TaxJar/Avalara if compliance needs grow. |
| Hosting | ✅ **Railway + Vercel** | Free tiers for MVP. Migrate to paid plans or AWS when justified by revenue. |

---

## MVP Service Choices (Subject to Change)

> ⚠️ **IMPORTANT**: The following choices are MVP decisions made to minimize initial costs. They are NOT permanent choices. The plan is to validate with free/cheap tiers, then migrate to better services if we get traction.

### Tier 1: Free (MVP) → Paid (Production)

| MVP Choice | When to Upgrade |
|---|---|
| **Railway (free tier)** | When storage/DB needs exceed free limits |
| **Vercel (free)** | Already unlimited for static |
| **Printful tax calc** | When tax compliance requires proper service (Avalara/TaxJar) |
| **Google Places (28k/mo)** | When address validation exceeds free quota |
| **SendGrid (100/day)** | When email volume exceeds 3k/month |

### Tier 2: Always Pay (Transaction-based)

| Service | Cost Structure | Notes |
|---|---|---|
| **Stripe** | 2.9% + 30¢ per transaction | No free tier - this is industry standard |
| **Printful/Printify** | Cost per product + fulfillment | Pay when you make sales |

### Tier 3: No Immediate Plans

| Future Choice | Status |
|---|---|
| **CloudFront CDN** | Only if asset performance is poor |
| **Managed database (AWS RDS)** | Only if Railway becomes limiting |
| **Full i18n CMS** | Only when multi-language support is required |

---

## Platform Fee Note

The 15% platform fee is set for MVP. When to consider changes:
- **Increase**: If operational costs exceed margin (after Stripe fees)
- **Decrease**: If competitive pressure requires it (unlikely for indie artists)
- **Per-artist**: Could vary by volume/success in future

---

## Phase Roadmap

| Phase | Goal | Trigger |
|---|---|---|
| **MVP** | Validate with 3 artists | Current |
| **Phase 2** | Multi-artist ecosystem (10+ artists) | MVP success |
| **Phase 3** | Official North American representation | 50+ artists |
| **Phase 4** | Industry-standard platform | Market leader |

See: [`02-features.md`](02-features.md) for detailed phase features.

---

## Update Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial specification created |
| 2026-06-02 | 0.2 | Added product categories and band genre tracking |
| 2026-06-02 | 0.3 | Added MVP service choices with upgrade paths (free → paid when justified) |
| 2026-06-02 | 0.4 | Added sourcing strategy document, fulfillment types, manufacturing partners, margin calculator |

---

## How to Use This Document

1. **Start here** when onboarding or reviewing project scope
2. **Link to detailed docs** for specific implementation details
3. **Update this document first** when making decisions
4. **Review with stakeholders** quarterly or at milestone

---

## Contact / Context

This project uses ultrawork-mode. All analysis, planning, and implementation follows the protocol defined in the system instructions.

**Current session**: Planning phase, pre-implementation  
**Next step**: Confirm tech stack decisions, then begin implementation planning