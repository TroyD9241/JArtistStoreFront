# Third-Party Integrations Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document covers the integration specifications for external services: **Stripe** (payments), **Printful/Printify** (print-on-demand fulfillment), and **TaxJar** (sales tax calculation).

---

## Stripe Integration

### Why Stripe

| Criteria | Stripe | Square | PayPal |
|---|---|---|---|
| Japan support | ✅ Full | ✅ Full | ✅ Full |
| US/CA/MX support | ✅ Full | ✅ Full | ✅ Full |
| Developer experience | ✅ Best | ✅ Good | ❌ Old API |
| Marketplace support | ✅ Stripe Connect | ❌ Limited | ❌ No |
| PCI compliance | ✅ SAQ-A | ✅ SAQ-A | ✅ SAQ-A |
| Webhook reliability | ✅ Excellent | ✅ Good | ❌ Unreliable |

### What We're Using Stripe For

1. **Payment processing**: Credit cards, Apple Pay, Google Pay
2. **Checkout Sessions**: Hosted checkout page (redirect)
3. **Payment webhooks**: Order confirmation, refunds
4. **Future**: Artist payouts via Stripe Connect (Phase 2)

### Integration Flow

```
Fan                    Frontend              Backend              Stripe
  │                       │                     │                    │
  │  1. Click checkout     │                     │                    │
  │──────────────────────>│                     │                    │
  │                       │  2. Create session  │                    │
  │                       │────────────────────>│                    │
  │                       │                     │  3. POST /sessions │
  │                       │                     │───────────────────>│
  │                       │                     │<───────────────────│
  │                       │<────────────────────│                    │
  │  4. Redirect to       │                     │                    │
  │  Stripe Checkout      │                     │                    │
  │<──────────────────────│                     │                    │
  │                       │                     │                    │
  │  5. Pay on Stripe     │                     │                    │
  │─────────────────────────────────────────────>│                   │
  │                       │                     │                    │
  │  6. Webhook: success   │                     │                    │
  │                       │                     │<───────────────────│
  │                       │                     │  7. Create order   │
  │                       │                     │────────────────────│
```

### API Reference

#### Create Checkout Session

```go
func CreateCheckoutSession(cart *Cart, shippingAddress *Address, shippingMethod string) (*stripe.CheckoutSession, error) {
    params := &stripe.CheckoutSessionParams{
        PaymentMethodTypes: stripe.StringSlice([]string{
            "card",
            "apple_pay",
            "google_pay",
        }),
        LineItems: cart.ToStripeLineItems(),
        Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
        SuccessURL: stripe.String("https://jartistmerch.com/orders/{CHECKOUT_SESSION_ID}/success"),
        CancelURL: stripe.String("https://jartistmerch.com/cart?cancelled=true"),
        ShippingAddressCollection: &stripe.CheckoutSessionShippingAddressCollectionParams{
            AllowedCountries: stripe.StringSlice([]string{"US", "CA", "MX"}),
        },
        ShippingOptions: []*stripe.CheckoutSessionShippingOptionParams{
            {
                ShippingRateData: &stripe.CheckoutSessionShippingOptionShippingRateDataParams{
                    Type: stripe.String("fixed_amount"),
                    FixedAmount: &stripe.CheckoutSessionShippingOptionShippingRateDataFixedAmountParams{
                        Amount:   stripe.Int64(int64(cart.ShippingCents)),
                        Currency: stripe.String("usd"),
                    },
                    DisplayName: stripe.String("Standard Shipping"),
                },
            },
        },
        TaxIDCollection: &stripe.CheckoutSessionTaxIDCollectionParams{
            Enabled: stripe.Bool(false), // We handle tax separately
        },
        Metadata: map[string]string{
            "cart_id": cart.ID.String(),
        },
    }

    return session.New(params)
}
```

#### Stripe Webhook Handler

```go
func HandleStripeWebhook(c *gin.Context) {
    payload, err := io.ReadAll(c.Request.Body)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read body"})
        return
    }

    sig := c.GetHeader("Stripe-Signature")
    event, err := webhook.ConstructEvent(payload, sig, webhookSecret)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature"})
        return
    }

    switch event.Type {
    case "checkout.session.completed":
        var session stripe.CheckoutSession
        json.Unmarshal(event.Data.Raw, &session)

        if err := ProcessOrderFromSession(&session); err != nil {
            // Handle error, maybe retry
            log.Printf("Error processing order: %v", err)
        }

    case "charge.refunded":
        var charge stripe.Charge
        json.Unmarshal(event.Data.Raw, &charge)

        if err := ProcessRefund(charge.PaymentIntent.ID, charge.AmountRefunded); err != nil {
            log.Printf("Error processing refund: %v", err)
        }
    }

    c.JSON(http.StatusOK, gin.H{"received": true})
}
```

### Data Stored

| Data | Storage | Notes |
|---|---|---|
| Stripe Session ID | `orders.stripe_session_id` | For lookup |
| Payment Intent ID | `orders.stripe_payment_intent` | For refunds |
| Card brand (last4) | NOT stored | We don't store this |
| Customer ID | NOT stored | Guest checkout, no customer ID |

### Refund Flow

```go
func ProcessRefund(paymentIntentID string, amountCents int64) error {
    pi, err := paymentintent.Get(paymentIntentID, nil)
    if err != nil {
        return err
    }

    params := &stripe.RefundParams{
        PaymentIntent: stripe.String(paymentIntentID),
        Amount:        stripe.Int64(amountCents),
    }

    refund, err := refund.New(params)
    if err != nil {
        return err
    }

    // Update order status
    order := FindByPaymentIntent(paymentIntentID)
    order.RefundAmountCents = amountCents
    order.RefundedAt = time.Now()
    order.Save()

    return nil
}
```

---

## Printful Integration

### Why Printful (for MVP)

| Factor | Printful | Printify |
|---|---|---|
| Quality control | ✅ Own facilities | ❌ Third-party network |
| Integration maturity | ✅ API stable | ⚠️ API complex |
| Product catalog | 300+ items | 1000+ items |
| Shipping times | 2-5 days | 3-7 days |
| Customer support | Direct | Via Printify |
| Cost | Higher | Lower (20-30%) |

**Recommendation for MVP**: Printful for quality, Printify as option for cost-sensitive artists.

### What We're Using Printful For

1. **Product catalog sync**: Get available products, variants, pricing
2. **Order submission**: Send orders when payment completes
3. **Tracking updates**: Webhooks for shipping status
4. **Returns handling**: Initiate returns, get labels

### Integration Flow

```
Backend              Printful API
    │                     │
    │  1. Sync products   │
    │<───────────────────>│
    │                     │
    │  2. Submit order    │
    │───────────────────>│
    │<───────────────────│
    │                     │
    │  3. Webhook: status │
    │<───────────────────│
```

### API Reference

#### Sync Products (Get Catalog)

```go
func SyncPrintfulProducts() ([]PrintfulProduct, error) {
    client := printful.NewClient(os.Getenv("PRINTFUL_API_KEY"))

    products, err := client.GetProducts()
    if err != nil {
        return nil, err
    }

    return products, nil
}
```

#### Create Printful Order

```go
type PrintfulOrder struct {
    ExternalID    string            `json:"external_id"` // Our order ID
    Recipient    PrintfulRecipient  `json:"recipient"`
    Items        []PrintfulItem     `json:"items"`
}

type PrintfulRecipient struct {
    Name        string `json:"name"`
    Address1    string `json:"address1"`
    City        string `json:"city"`
    StateCode   string `json:"state_code"`
    CountryCode string `json:"country_code"`
    Zip         string `json:"zip"`
    Email       string `json:"email"`
}

func SubmitToPrintful(order *Order) (*PrintfulOrderResult, error) {
    client := printful.NewClient(os.Getenv("PRINTFUL_API_KEY"))

    pfOrder := PrintfulOrder{
        ExternalID: order.ID.String(),
        Recipient: PrintfulRecipient{
            Name:        order.ShippingAddress.Name,
            Address1:    order.ShippingAddress.Line1,
            City:        order.ShippingAddress.City,
            StateCode:   order.ShippingAddress.State,
            CountryCode: order.ShippingAddress.Country,
            Zip:         order.ShippingAddress.PostalCode,
            Email:       order.CustomerEmail,
        },
        Items: []PrintfulItem{}, // Populated from order items
    }

    result, err := client.CreateOrder(&pfOrder)
    if err != nil {
        return nil, err
    }

    return result, nil
}
```

### Webhook Handler

```go
func HandlePrintfulWebhook(c *gin.Context) {
    var payload PrintfulWebhookPayload
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    switch payload.Event {
    case "package_shipped":
        order := FindByExternalID(payload.Order.ExternalID)
        order.Status = "shipped"
        order.PodTrackingNumber = payload.Tracking.TrackingNumber
        order.PodTrackingURL = payload.Tracking.URL
        order.Save()

        // Send notification email to customer
        SendShippingNotification(order)

    case "order_failed":
        order := FindByExternalID(payload.Order.ExternalID)
        order.Status = "failed"
        order.Save()

        // Alert admin
        AlertAdmin("Order failed", order.ID)
    }

    c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

---

## Printify Integration (Alternative)

### Why Printify as Alternative

**For cost-sensitive artists:**
- 20-30% cheaper than Printful
- More product variety
- Same workflow (API-based)

**Trade-offs:**
- Quality varies by print provider
- Support more complex
- More integration overhead

### Integration Differences

Printify has a different API structure:
- Marketplace model (choose print providers per product)
- Different webhook format
- Requires provider selection per item

**Recommended approach**: Build Printful first, abstract the provider. Add Printify as second provider later when artist demand exists.

---

## TaxJar Integration

> ⚠️ **MVP NOTE**: For initial validation, we will use Printful's built-in tax calculation rather than a dedicated service. TaxJar/Avalara will be added when compliance needs grow.

### Why TaxJar (Future)

| Factor | TaxJar | Avalara | Manual |
|---|---|---|---|
| US state coverage | ✅ Full (50 states) | ✅ Full | ❌ Impossible |
| Canada GST/HST | ✅ Provincial rates | ✅ Full | ❌ Complex |
| API simplicity | ✅ Good | ⚠️ Complex | N/A |
| Cost | ~$50-100/month | ~$200+/month | Free (but risky) |
| AutoFile (optional) | ✅ Available | ✅ Available | N/A |

**Plan**: TaxJar at ~$50/month when we have enough volume to justify the cost.

### MVP Approach: Printful Tax Calculation

Printful includes basic tax calculation with their API:
- US state sales tax rates
- Canadian GST/HST rates
- Applied at checkout for POD orders

This is sufficient for MVP validation. We'll know within 1-2 months if we need to upgrade.

### Integration Flow

```
Frontend              Backend              TaxJar
    │                     │                   │
    │  1. Cart update     │                   │
    │────────────────────>│                   │
    │                     │  2. GET tax rate  │
    │                     │─────────────────>│
    │                     │<─────────────────│
    │  3. Show tax        │                   │
    │<────────────────────│                   │
```

### API Reference

#### Calculate Tax

```go
type TaxjarAddress struct {
    Country     string `json:"country"`
    State      string `json:"state"`
    Zip        string `json:"zip"`
    City       string `json:"city"`
    Street     string `json:"street"`
}

type TaxjarNexus struct {
    AddressID string `json:"address_id"`
    Country  string `json:"country"`
    State    string `json:"state"`
    Zip      string `json:"zip"`
}

func CalculateTax(shippingAddress *TaxjarAddress, amountCents int64) (*TaxResult, error) {
    client := taxjar.NewClient(os.Getenv("TAXJAR_API_KEY"))

    params := taxjar.TaxForOrderParams{
        FromCountry: "US",
        FromState:   "CA", // Origin warehouse state
        FromZip:     "90001",
        ToCountry:   shippingAddress.Country,
        ToState:     shippingAddress.State,
        ToZip:       shippingAddress.Zip,
        Amount:      float64(amountCents) / 100.0,
        Shipping:    0, // Shipping calculated separately
    }

    tax, err := client.TaxForOrder(&params)
    if err != nil {
        return nil, err
    }

    return &TaxResult{
        AmountCents: int64(tax.AmountToCollect * 100),
        Rate:        tax.TaxRate,
        Jurisdiction: tax.Jurisdiction.Name,
    }, nil
}
```

#### Commit Tax (for remittance tracking)

```go
func CommitTax(order *Order) error {
    client := taxjar.NewClient(os.Getenv("TAXJAR_API_KEY"))

    params := taxjar.NewOrderParams{
        TransactionID: order.OrderNumber,
        TransactionDate: order.CreatedAt.Format("2006-01-02"),
        Amount: float64(order.TotalCents - order.TaxCents) / 100.0,
        Shipping: float64(order.ShippingCents) / 100.0,
        TaxAmount: float64(order.TaxCents) / 100.0,
        FromState: "CA",
        ToState: order.ShippingAddress.State,
        ToZip: order.ShippingAddress.PostalCode,
    }

    _, err := client.CreateOrder(&params)
    return err
}
```

### Tax Nexus Strategy

**MVP concern**: When do we have tax nexus in a state?

| Nexus Type | Trigger | Implication |
|---|---|---|
| **Physical** | Warehouse, office, employee in state | Immediate nexus |
| **Economic** | $100k+ sales OR 200+ transactions in state | Varies by state |
| **Affiliate** | Referrers in state promoting for commission | Rare, case-by-case |

**For MVP with low volume**: Economic nexus thresholds unlikely to be reached. Monitor sales and register states as needed.

**Long-term strategy**: Use TaxJar's Nexus API to track nexus per state. Register in states where threshold approaches.

---

## Error Handling

### Stripe Errors

| Error | Handling |
|---|---|
| Card declined | Show fan error message, allow retry with different card |
| Network timeout | Retry 3 times with exponential backoff |
| Webhook signature mismatch | Log, reject, alert admin |
| Insufficient funds | Handle as partial payment, admin alert |

### Printful/Printify Errors

| Error | Handling |
|---|---|
| Product discontinued | Alert artist, hide product, refund order |
| Address invalid | Hold order, request customer verify address |
| Out of stock | Alert artist, offer refund or wait for restock |
| API rate limit | Queue orders, process in batch |

### TaxJar Errors

| Error | Handling |
|---|---|
| API unavailable | Default to 0% tax, log for reconciliation later |
| Invalid address | Use zip-level fallback, flag for manual review |
| Rate not found | Log, use state-level fallback |

---

## Testing

### Stripe Test Mode

```go
// Use test API keys
STRIPE_SECRET_KEY=sk_test_...

// Test card numbers
4242 4242 4242 4242 // Success
4000 0000 0000 0002 // Always decline
```

### TaxJar Test Mode

```go
// Sandbox API
TAXJAR_API_KEY=test_...

// Test addresses
TaxJar provides test nexus addresses
```

### Printful Test Mode

```go
// Test mode via API
PRINTFUL_API_KEY=test_...

// Test product IDs
Use sandbox product catalog
```

---

## Rate Limits

| Service | Limit | Strategy |
|---|---|---|
| Stripe | 100 requests/second | Built-in retry with exponential backoff |
| Printful | 300 requests/minute | Queue system, 100ms delay between calls |
| Printify | 120 requests/minute | Same as Printful |
| TaxJar | 500 requests/minute | Cache rates, refresh daily |

---

## Environment Variables

```bash
# Stripe
STRIPE_PUBLIC_KEY=pk_test_...
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...

# Printful
PRINTFUL_API_KEY=...

# Printify
PRINTIFY_API_KEY=...

# TaxJar
TAXJAR_API_KEY=...
```

---

## Related Documents

| Document | Purpose |
|---|---|
| `01-architecture.md` | System architecture |
| `02-features.md` | Feature definitions and scope |
| `03-database-journeys.md` | Data model and user flows |
| `04-api-endpoints.md` | API endpoint specifications |
| `05-infrastructure.md` | Infrastructure setup |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |