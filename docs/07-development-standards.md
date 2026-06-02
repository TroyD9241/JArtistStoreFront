# Development Standards Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document defines the development standards, tooling requirements, and operational practices for the platform. All team members and contributors must follow these standards.

---

## 1. Git Workflow

### 1.1 Branch Strategy

```
main                → Production-ready, always deployable
├── develop         → Integration branch for features
├── feature/*       → Individual feature branches
├── fix/*           → Bug fix branches
└── hotfix/*        → Emergency production fixes
```

**Rules:**
- `main` is protected - requires PR + review to merge
- `develop` is the default branch for day-to-day work
- Feature branches named: `feature/description-short`
- All branches must pass CI before merge

### 1.2 Commit Messages

Format: `<type>(<scope>): <description>`

**Types:**
- `feat` - New feature
- `fix` - Bug fix
- `refactor` - Code change with no feature/fix
- `test` - Adding or updating tests
- `docs` - Documentation changes
- `chore` - Build process, tooling, deps

**Examples:**
```
feat(store): add genre filtering to artist list
fix(checkout): resolve tax calculation edge case
test(api): add coverage for Stripe webhook failures
docs(infrastructure): update Railway deployment guide
```

### 1.3 Git Hooks

**Location:** `.git/hooks/`

**Pre-commit hook** (must pass before commit):
1. Run lint (gofmt, eslint)
2. Run type checks
3. Run unit tests for changed files

**Pre-push hook** (must pass before push):
1. Run full test suite
2. Run integration tests
3. Verify no debug code (console.log, print statements)

**Install hooks automatically:**
```bash
# In Makefile or package.json scripts
git config core.hooksPath .githooks
```

---

## 2. Testing Requirements

### 2.1 Test Pyramid

```
        ┌───────────┐
        │    E2E    │  ← 5% of tests (critical paths only)
        ├───────────┤
        │  Integr.  │  ← 20% of tests (API endpoints, DB)
        ├───────────┤
        │   Unit    │  ← 75% of tests (business logic)
        └───────────┘
```

### 2.2 Coverage Requirements

| Layer | Minimum Coverage | Notes |
|---|---|---|
| **Unit tests** | 80% | Business logic, utilities, helpers |
| **Integration tests** | 70% | API endpoints, DB operations |
| **E2E tests** | Critical paths | Checkout, auth, core user flows |

**Coverage enforced in CI:**
- PRs with coverage below thresholds will fail
- Coverage reports generated on every build
- Target: 80% overall, 100% for payment-related code

### 2.3 What to Test

**Unit Tests (every function/logic):**
- Business logic (royalty calculations, tax)
- Data transformations (currency, dates)
- Validation (input validation, enum checks)
- Error handling paths

**Integration Tests (every endpoint):**
- Happy path
- Auth failures (401, 403)
- Validation errors (400)
- Not found (404)
- Edge cases (empty cart, invalid addresses)

**E2E Tests (critical user journeys):**
- Fan: Browse → Cart → Checkout → Confirmation
- Artist: Login → Dashboard → Create Product
- Admin: Login → Order Management → Refund

### 2.4 Test Database

- Use test containers (Postgres in Docker)
- Each test suite gets fresh migrations
- Tests run in isolation (no shared state)
- Use transactions that rollback after each test

### 2.5 Mocking Strategy

| Use real | Mock |
|---|---|
| Database | ❌ Mock - use test containers |
| Stripe API | ✅ Mock with stripe-mock or test mode |
| TaxJar API | ✅ Mock with test responses |
| POD APIs | ✅ Mock with test data |
| Time/Date | ✅ Mock with clock library |
| External HTTP | ✅ Mock with httpmock |

---

## 3. Test-Driven Development (TDD)

### 3.1 TDD Workflow

**Red → Green → Refactor:**

```
1. Write failing test
   → Describe expected behavior
   → Run, verify it fails

2. Write minimal code to pass
   → Implement just enough for test to pass
   → No "future-proofing" or extra features

3. Refactor
   → Clean up code
   → Ensure tests still pass
   → No new behavior without new test
```

### 3.2 When to Use TDD

| Scenario | TDD Required |
|---|---|
| New feature | ✅ Write tests before code |
| Bug fix | ✅ Write failing test first |
| Refactor | ✅ Ensure tests pass after |
| Hotfix | ⚠️ Write tests after, but test first |

### 3.3 Test Naming

```go
// Go: Table-driven tests with descriptive names
func TestRoyaltyCalculation(t *testing.T) {
    tests := []struct {
        name     string
        input    OrderItem
        expected int64
    }{
        {
            name:     "15% fee on $30 sale = $4.50 royalty",
            input:    OrderItem{PriceCents: 3000, PlatformFeePercent: 15},
            expected: 450,
        },
    }
    // ...
}
```

```typescript
// TypeScript: Descriptive test names
describe('RoyaltyService', () => {
  it('should calculate 15% fee on $30 sale as $4.50 royalty', () => {
    // ...
  });
});
```

---

## 4. Error Logging and Handling

### 4.1 Error Types

| Type | Example | Response |
|---|---|---|
| **Validation** | Invalid email | 400 + field errors |
| **Auth** | Bad token | 401 + "Unauthorized" |
| **Forbidden** | No permission | 403 + "Forbidden" |
| **Not found** | Product missing | 404 + "Not found" |
| **Business** | Out of stock | 422 + reason |
| **Server** | DB connection | 500 + "Internal error" |
| **External** | Stripe down | 503 + "Service unavailable" |

### 4.2 Error Response Format

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input",
    "request_id": "req-abc123",
    "details": [
      { "field": "email", "message": "Must be valid email" }
    ]
  }
}
```

**Every error includes:**
- `code`: Machine-readable error type
- `message`: Human-readable description
- `request_id`: Correlation ID for support

### 4.3 Logging Standards

**Log levels:**
- `DEBUG` - Detailed info (not in production)
- `INFO` - Business events (order created, refund processed)
- `WARN` - Unexpected but handled (retry succeeded)
- `ERROR` - Failures needing attention

**Required logging:**
```go
// Every request
log.Info("request", 
  "method", r.Method,
  "path", r.URL.Path,
  "request_id", requestID,
  "duration_ms", duration)

log.Error("request failed",
  "error", err.Error(),
  "request_id", requestID)
```

**Never log:**
- Passwords or secrets
- Full credit card numbers
- PII beyond what's necessary
- Authentication tokens (redact)

### 4.4 Alerting

| Condition | Action |
|---|---|
| Error rate > 5% | Page on-call |
| Response time > 2s | Alert monitoring |
| Payment webhook failures | Immediate alert |
| DB connection failures | Page on-call |

### 4.5 Structured Logging (JSON)

```json
{
  "timestamp": "2024-06-02T10:30:00Z",
  "level": "error",
  "request_id": "req-abc123",
  "event": "stripe_webhook_failed",
  "error": "signature mismatch",
  "service": "api",
  "version": "1.0.0"
}
```

**Use structured logging in Go:**
- `zerolog` or `zap` for JSON logs
- Include correlation IDs in every log entry

---

## 5. Mobile-Optimized Design

### 5.1 Why Mobile-First

**Primary traffic source:** Social media links (Instagram, Twitter/X, TikTok)
- Fans click links on mobile
- Artists share from mobile apps
- Most traffic will be phone users

### 5.2 Responsive Breakpoints

```css
/* Mobile first */
--mobile: 320px - 767px
--tablet: 768px - 1023px
--desktop: 1024px+
```

**Core experience is mobile.** Desktop is enhancement.

### 5.3 Performance Targets

| Metric | Mobile Target |
|---|---|
| First Contentful Paint | < 1.5s |
| Time to Interactive | < 3s |
| Largest Contentful Paint | < 2.5s |
| Cumulative Layout Shift | < 0.1 |

**Why:** Mobile users on cellular networks, older devices.

### 5.4 Mobile UX Requirements

| Feature | Requirement |
|---|---|
| **Touch targets** | Minimum 44x44px |
| **Font size** | Minimum 16px body, 14px secondary |
| **Spacing** | 8px grid system |
| **Forms** | Large inputs, clear labels |
| **Navigation** | Bottom nav for key actions |
| **Images** | Lazy load, WebP preferred |
| **Checkout** | Minimal steps, Apple/Google Pay prominent |

### 5.5 Social Media Integration

| Platform | Consideration |
|---|---|
| **Instagram** | Links open in in-app browser - test Safari/WebView |
| **Twitter/X** | Cards must render correctly in timeline |
| **TikTok** | Link clicks open webview |
| **Discord** | Must work in embedded browser |

**Test on:**
- iOS Safari
- iOS WebView (Instagram/TikTok)
- Chrome Mobile
- Android WebView

### 5.6 Image Optimization

```html
<!-- Responsive images -->
<img 
  src="mobile.webp"
  srcset="mobile.webp 400w, tablet.webp 800w, desktop.webp 1200w"
  sizes="(max-width: 768px) 100vw, 50vw"
  loading="lazy"
  alt="Product image"
/>
```

---

## 6. Code Quality Requirements

### 6.1 Language Standards

**Go:**
- Run `gofmt` before commit
- Use `golangci-lint` for linting
- Follow standard Go project layout
- Error handling: wrap with context, never ignore

**TypeScript:**
- Strict mode enabled
- ESLint + Prettier
- No `any` type (except rare external lib compatibility)
- Explicit return types on exported functions

### 6.2 Dependencies

**Allowed:**
- Direct imports for features
- Pinned versions in `go.mod` / `package.json`

**Prohibited:**
- Unpinned versions (always use `v1.2.3` not `latest`)
- Unmaintained packages (>1 year no updates)
- Packages with known security issues

**Update policy:**
- Security patches: update immediately
- Minor versions: update monthly
- Major versions: evaluate per-release

---

## 7. CI/CD Requirements

### 7.1 Pipeline Stages

```
Push → Lint → Unit Tests → Integration Tests → Build → Deploy
      │        │              │               │
      │        │              │               └── Railway preview
      │        │              │
      │        │              └── Docker containers
      │        │
      │        └── Coverage check (fail if < 80%)
      │
      └── gofmt, golangci-lint, eslint, prettier
```

### 7.2 Required Checks

All must pass before merge:
- [ ] Lint (no errors)
- [ ] Type check (no errors)
- [ ] Unit tests (100% pass)
- [ ] Integration tests (100% pass)
- [ ] Coverage thresholds met
- [ ] Build succeeds

### 7.3 Deployment

**Branches:**
- `main` → Production (auto-deploy)
- `develop` → Staging (auto-deploy)
- `feature/*` → Preview (Railway preview URLs)

---

## 8. Security Requirements

### 8.1 Data Handling

| Data | Storage | Notes |
|---|---|---|
| Passwords | bcrypt (cost 12) | Never log or display |
| Payment tokens | Stripe only | Never store card data |
| Bank info | AES-256-GCM | Encrypted at rest |
| PII | Minimized | Delete when not needed |

### 8.2 Dependencies

**Security scanning:**
- `gosec` for Go vulnerabilities
- `npm audit` for Node vulnerabilities
- Snyk or Dependabot for automated alerts

### 8.3 Secrets Management

```bash
# Never commit secrets to git
# Use environment variables or secret manager
STRIPE_SECRET_KEY=sk_live_...
TAXJAR_API_KEY=...
```

**Railway secrets:**
- Use Railway environment variables
- Never expose in logs or responses

---

## Related Documents

| Document | Purpose |
|---|---|
| `SPEC.md` | Project overview |
| `01-architecture.md` | System architecture |
| `03-database-journeys.md` | Data model |
| `04-api-endpoints.md` | API specifications |
| `05-infrastructure.md` | Infrastructure setup |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |