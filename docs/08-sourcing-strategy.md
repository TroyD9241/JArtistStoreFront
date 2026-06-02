# Sourcing Strategy Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document defines the sourcing strategy for the International Artist Merch Platform, covering what products we offer, who manufactures them, and how fulfillment works. Goal is to maximize product diversity while minimizing upfront costs and inventory risk for MVP validation.

> ⚠️ **MVP APPROACH**: We focus on products that are affordable to produce in small quantities, have low MOQ requirements, and can be fulfilled via POD or dropshipping. Expensive items (vinyl, CDs, figures) are only supported if artists already have inventory - we do not buy stock.

---

## Product Categories

### Tier 1: Print-on-Demand (POD) ✅ MVP Ready

| Category | Products | Production | MOQ | Notes |
|---|---|---|---|---|
| **Apparel** | T-shirts, hoodies, tanks, jackets, dresses | Printful/Printify | 1 | Ship 3-7 days |
| **Accessories** | Tote bags, drawstring bags, Fanny packs | Printful/Printify | 1 | Ship 3-7 days |
| **Home Goods** | Mugs, pillows, blankets, ornaments | Printful/Printify | 1 | Ship 3-7 days |
| **Art Prints** | Posters, canvas prints, framed prints | Printful/Printify | 1 | Ship 3-7 days |
| **Tech Accessories** | Phone cases, mousepads, laptop sleeves | Printful/Printify | 1 | Ship 3-7 days |
| **Stationery** | Stickers, notepads, postcards | Printful | 1 | Ship 3-7 days |

**POD Providers:**
- **Printful** - Primary, higher quality, built-in tax calculation
- **Printify** - Alternative for cost-sensitive artists, wider product range

### Tier 2: Small Batch US Manufacturing ✅ MVP Ready

| Category | Products | MOQ | Cost/Unit | Lead Time |
|---|---|---|---|---|
| **Enamel Pins** | Soft/hard enamel lapel pins | 25-50 | $2.50-4.00 | 2-4 weeks |
| **Patches** | Embroidered, PVC, woven | 10-25 | $1.00-3.00 | 1-2 weeks |
| **Stickers** | Vinyl, die-cut, sheets | 50-100 | $0.20-0.50 | 3-5 days |
| **Apparel (custom)** | T-shirts, hoodies (NOT POD) | 50-100 | $3.00-8.00 | 4-6 weeks |

### Tier 3: Artist Inventory (Future) ⚠️

| Category | Products | How It Works |
|---|---|---|
| **Physical Media** | CDs, vinyl, cassettes | Artist ships stock to 3PL, we fulfill |
| **Artisanal Items** | Handmade goods, limited runs | Artist holds inventory, ships direct or to 3PL |
| **Import Items** | Japaneseexclusive merch | Artist sources, ships to us |

### Tier 4: Platform Stock (Future) ❌ Not MVP

| Category | Products | Why Excluded |
|---|---|---|
| **Bulk Vinyl** | 500+ unit pressings | Capital risk, storage costs |
| **Mass-Produced Figures** | Vinyl figures, statues | High upfront, slow turnover |
| **Convention Inventory** | Pre-printed event merch | Requires accurate demand forecasting |

---

## Recommended Manufacturing Partners

### Print-on-Demand (Existing Integration)

| Provider | Products | MOQ | Cost | Notes |
|---|---|---|---|---|
| **Printful** | Apparel, mugs, prints, accessories | 1 | $3-15/product | Built-in tax calc, best quality |
| **Printify** | Same + more product types | 1 | 20-30% cheaper | Variable quality, no tax calc |

### Enamel Pins & Patches (US-Based)

| Provider | Products | MOQ | Cost/Unit | Lead Time | Notes |
|---|---|---|---|---|---|
| **Stadri Emblems** | Soft enamel pins | 25 | $2.29-5.93 | 2-3 weeks | Lowest US prices |
| **Ninja Patches** | Embroidered/PVC patches | 10 | $1.34-3.00 | 5-7 days | Fast, no setup fees |
| **Ninja Patches** | Stickers | 50 | $0.22-0.42 | 3-5 days | Cheap, fast |
| **Sticker Mule** | Acrylic pins, stickers | 10 | $1.90+ | 4 days | Premium quality |
| **Wizard Pins** | Enamel pins | 25 | $63+ (flat) | 6 weeks | US-made, premium |

### Custom Apparel (US Manufacturing)

| Provider | Products | MOQ | Cost/Unit | Lead Time | Notes |
|---|---|---|---|---|---|
| **1&9 Apparel** | T-shirts, hoodies, hats | 50 | $1.50-4.50 | 4-6 weeks | Very low MOQ |
| **Suedeon Apparel** | T-shirts, hoodies, jackets | 50 | $3.00-8.00 | 4-6 weeks | Export quality |
| **Cultus Apparel** | Full-service manufacturing | 50+ | Varies | 15 days | US-based team |

---

## Cost Breakdown & Margin Calculator

### Example: Enamel Pin (1.25" soft enamel)

| Line Item | Cost | Notes |
|---|---|---|
| Manufacturing (100 qty) | $2.50/pin | From Stadri |
| Shipping to warehouse | $0.25/pin | Estimate |
| 3PL fulfillment | $2.00/order | Pick, pack, ship |
| **Total cost** | **$4.75/pin** | Before allocation |
| Stripe fee (2.9% + 30¢ on $12 sale) | $0.65 | |
| Platform fee (15%) | $1.80 | |
| **Artist payout** | **$7.05** | On $12 sale |
| **Platform margin** | **$2.50** | Per sale |

### Example: Embroidered Patch (2" size)

| Line Item | Cost | Notes |
|---|---|---|
| Manufacturing (50 qty) | $1.50/patch | From Ninja Patches |
| Shipping | $0.15/patch | Estimate |
| 3PL fulfillment | $1.50/order | If not direct |
| **Total cost** | **$3.15/patch** | |
| Stripe fee (2.9% + 30¢ on $8 sale) | $0.53 | |
| Platform fee (15%) | $1.20 | |
| **Artist payout** | **$3.87** | On $8 sale |
| **Platform margin** | **$0.90** | Per sale |

### Example: POD T-Shirt

| Line Item | Cost | Notes |
|---|---|---|
| Printful cost | $6.00 (avg) | Varies by product |
| Shipping to customer | $5.00 | Flat rate |
| Stripe fee (2.9% + 30¢ on $25 sale) | $1.03 | |
| Platform fee (15%) | $3.75 | |
| **Artist payout** | **$11.22** | On $25 sale |
| **Platform margin** | **$2.00** | After Printful + shipping |

---

## Fulfillment Strategy

### Model A: POD (Printful/Printify)

```
Fan orders POD product
        ↓
Stripe payment received
        ↓
Order sent to Printful/Printify API
        ↓
POD produces and ships direct to fan
        ↓
Platform receives webhook, updates order status
        ↓
Royalty calculated (cost = POD price + shipping + Stripe fee)
```

**Pros:**
- No inventory risk
- No storage costs
- Unlimited product variations
- Automatic restock

**Cons:**
- Higher per-unit cost
- Longer delivery times (3-7 days production)
- Quality control less direct

### Model B: Small Batch (Pins/Patches/Stickers)

```
Platform orders products from manufacturer
        ↓
Products ship to Railway storage (or artist's location)
        ↓
Fan orders product
        ↓
Order sent to 3PL or direct ship
        ↓
Platform tracks shipment, updates order
        ↓
Royalty calculated (cost = unit cost + fulfillment)
```

**Pros:**
- Lower per-unit cost at scale
- Faster shipping (items already made)
- Better quality control

**Cons:**
- Inventory risk (must predict demand)
- Storage costs (min $20/pallet/month)
- Cash tied up in stock

### Model C: Artist Inventory (Physical Media)

```
Artist has existing stock (CDs, vinyl, etc.)
        ↓
Artist ships to our 3PL or keeps at their location
        ↓
Fan orders from platform
        ↓
Order routed to artist for fulfillment
        ↓
Platform tracks, takes commission on sale
        ↓
Artist ships direct to fan
```

**Pros:**
- No platform capital risk
- Supports all product types
- Works for rare/expensive items

**Cons:**
- Complex logistics
- Slower fulfillment
- Quality varies by artist

### Model D: Dropship (Artist Direct)

```
Fan orders from platform
        ↓
Platform routes order to artist
        ↓
Artist ships direct from their location
        ↓
Platform takes commission, artist keeps rest
```

**Pros:**
- Zero platform logistics
- Works for any product
- No storage costs

**Cons:**
- No quality control
- Slower shipping
- Hard to track delivery

---

## Fulfillment Type by Product

| Product Type | Fulfillment Model | Notes |
|---|---|---|
| POD apparel | **Model A** | Printful/Printify only |
| POD accessories | **Model A** | Printful/Printify only |
| Enamel pins | **Model B** | Order in batches, hold inventory |
| Patches | **Model B** | Order in batches, hold inventory |
| Stickers | **Model B** | Order in batches, hold inventory |
| CDs (artist inventory) | **Model C** | Artist ships to 3PL |
| Vinyl (artist inventory) | **Model C** | Artist ships to 3PL |
| Custom apparel | **Model B or C** | Depends on volume |

---

## Inventory Strategy

### MVP Phase (0-50 orders/month)

| Strategy | Implementation |
|---|---|
| **POD for all apparel** | Printful only, no inventory |
| **Small batch pins/patches** | Order 50-100 at a time, store at office/home |
| **No physical media** | Artists dropship or ship direct |

### Growth Phase (50-200 orders/month)

| Strategy | Implementation |
|---|---|
| **Expand small batch** | 200-500 units per run |
| **Add 3PL for pins/patches** | Use fulfillment service |
| **Add artist inventory** | Artists ship to 3PL |

### Scale Phase (200+ orders/month)

| Strategy | Implementation |
|---|---|
| **Dropship model for custom apparel** | Partner with US manufacturer |
| **Bulk ordering** | 1000+ units per run |
| **Own warehouse** | Dedicated storage |

---

## Partner Integration Priority

| Phase | Partners to Integrate | Effort |
|---|---|---|
| **MVP** | Printful (existing), add Stadri for pins | Low |
| **MVP+** | Add Ninja Patches for patches/stickers | Low |
| **Phase 2** | Add 3PL integration for inventory items | Medium |
| **Phase 3** | Add custom apparel manufacturers (1&9, etc.) | Medium |

---

## Quality Control

### POD Products
- Printful/Printify have built-in QC
- Monitor customer complaints
- Track return rates per product

### Small Batch (Pins/Patches)
- Order samples before bulk runs
- Inspect first 10 units before shipping
- Set return rate thresholds

### Artist Inventory
- Require artist to ship quality-checked items
- Spot check incoming inventory
- Clear QC standards in artist agreement

---

## Cost Optimization

### For Pins/Patches/Stickers

1. **Order larger quantities** - Prices drop 40-60% at 500+ units
2. **Use US manufacturers** - No tariffs, faster, simpler logistics
3. **Consolidate shipments** - Combine orders to save on shipping
4. **Standardize sizes** - Use common sizes to reduce mold costs

### For Custom Apparel

1. **Start with 1&9 or Suedeon** - Lower MOQ than overseas
2. **Test with small runs first** - 50 units before 500
3. **Use blanks** - Customize after, not before
4. **Plan seasonal inventory** - Order before tour season

---

## Related Documents

| Document | Purpose |
|---|---|
| `SPEC.md` | Project overview |
| `02-features.md` | Feature definitions |
| `03-database-journeys.md` | Data model including inventory |
| `06-third-party-integrations.md` | POD, Stripe, TaxJar integrations |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |