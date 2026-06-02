# Infrastructure Document

**Project:** International Artist Merch Platform  
**Last Updated:** 2026-06-02  
**Status:** Draft

---

## Overview

This document defines the infrastructure architecture for the platform, targeting deployment on **Railway** for managed services with **AWS** for specific needs (S3, CloudFront).

> ⚠️ **MVP NOTE**: Infrastructure choices below are for initial validation. Free tiers used where possible. Plan to migrate to paid services as volume warrants.

**Design Principles:**
- Minimize ops burden and cost for MVP validation
- Zero infrastructure to manage for MVP
- Scale to production without re-architecture
- Cost-effective for validation phase

---

## Technology Stack

| Component | Service | Rationale |
|---|---|---|
| **Frontend** | React + Vite, deployed on **Railway** | Static hosting, edge deployment |
| **Backend** | Go (Gin/Echo), deployed on **Railway** | Container-based, easy scaling |
| **Database** | **Railway Postgres** | Managed, no ops overhead |
| **Payments** | Stripe | Industry standard |
| **Storage** | AWS S3 | Product images, assets |
| **CDN** | AWS CloudFront | Fast global asset delivery |
| **Domain/DNS** | Route 53 or Cloudflare | Your preference |

---

## Railway Setup

### Why Railway

- **Managed Postgres** - no server maintenance
- **Native Go support** - drop a Dockerfile, deploy
- **Environment variables** - secrets management built-in
- **Preview environments** - test before production
- **Pricing** - pay for what you use, generous free tier

### Alternative Options (if Railway doesn't fit)

| Provider | Pros | Cons |
|---|---|---|
| **Render** | Similar to Railway, good Go support | Slower deployments |
| **Fly.io** | Better global distribution | More complex setup |
| **Railway** | Best developer experience | Newer, fewer regions |
| **AWS ECS** | Full control, familiar | High ops burden |

---

## Architecture Diagram

```
                         Internet
                             │
                             ▼
                    ┌────────────────┐
                    │   CloudFront   │
                    │   (CDN/Asset)  │
                    └────────┬───────┘
                             │
                    ┌────────▼───────┐
                    │    Railway      │
                    │  (Frontend)    │
                    │  React + Vite  │
                    └────────┬───────┘
                             │ HTTPS
                             │
              ┌──────────────┴──────────────┐
              │                             │
     ┌────────▼────────┐          ┌────────▼────────┐
     │   Railway       │          │   Railway       │
     │   (Backend)     │          │   (Worker)      │
     │   Go API        │          │   Background    │
     └────────┬────────┘          └────────┬────────┘
              │                             │
              │         ┌───────────────────┤
              │         │                   │
     ┌────────▼────────▼────────┐  ┌────────▼────────┐
     │      Railway Postgres     │  │      AWS S3      │
     │      (Primary DB)        │  │   (File Storage) │
     └─────────────────────────┘  └──────────────────┘
```

---

## Environment Variables

### Backend (Go)

```bash
# App
APP_ENV=production
APP_PORT=8080
APP_URL=https://api.jartistmerch.com

# Database
DATABASE_URL=postgresql://user:pass@host:5432/dbname

# Stripe
STRIPE_PUBLIC_KEY=pk_live_...
STRIPE_SECRET_KEY=sk_live_...
STRIPE_WEBHOOK_SECRET=whsec_...

# TaxJar
TAXJAR_API_KEY=...
TAXJAR_USERNAME=...  # For Avalara alternative

# POD Providers
PRINTFUL_API_KEY=...
PRINTIFY_API_KEY=...

# Security
JWT_SECRET=your-256-bit-secret
ENCRYPTION_KEY=your-32-byte-key  # For bank info encryption

# CORS
ALLOWED_ORIGINS=https://jartistmerch.com,https://www.jartistmerch.com
```

### Frontend (React)

```bash
# API
VITE_API_URL=https://api.jartistmerch.com
VITE_STRIPE_PUBLIC_KEY=pk_live_...

# Analytics (optional)
VITE_GA_ID=G-XXXXXXXXXX
```

---

## Deployment Pipeline

### 1. Development

```
Local Machine
     │
     │ git push
     ▼
GitHub (main branch)
     │
     ├──► Railway Auto-Deploy (production)
     │
     └──► Railway Preview (PRs)
```

### 2. Production Deployment

1. **Code merged to `main`**
2. **Railway detects change** → starts build
3. **Build Go binary** → create Docker image
4. **Run migrations** → schema updates
5. **Deploy to Railway** → zero downtime
6. **Invalidate CloudFront** → if assets changed

### 3. Database Migrations

```bash
# Run migrations via Railway CLI
railway run migrate

# Or in code at startup (Go)
if err := db.Migrate(); err != nil {
    log.Fatal(err)
}
```

---

## Database Schema (Railway Postgres)

**Connection:**
- Use `DATABASE_URL` environment variable
- Connection pooling via `pgxpool` (Go)
- Max 20 connections for Railway tier

**Migrations:**
- Use `golang-migrate` or similar
- Store migrations in `/db/migrations`
- Run at application startup OR via CLI

---

## File Storage (AWS S3)

### Bucket Structure

```
jartistmerch-assets
├── /products
│   └── /{artist_id}
│       └── /{product_id}
│           ├── main.jpg
│           ├── gallery-1.jpg
│           └── gallery-2.jpg
├── /banners
│   └── /{artist_id}
│       └── banner.jpg
└── /exports
    └── /royalties
        └── 2024-06.csv
```

### S3 Policies

- **Public read** for product images (CloudFront cached)
- **Private** for exports, royalty statements
- **Bucket policy** enforces HTTPS only

### CloudFront Distribution

```
Origin: jartistmerch-assets.s3.amazonaws.com
Behaviors:
  - /products/* → cache 1 year (immutable)
  - /banners/* → cache 1 day
  - /exports/* → no cache (private)
```

---

## Domain & DNS

### Options

| Provider | Pros | Cons |
|---|---|---|
| **Cloudflare** | CDN, DNS, SSL, easy | Less control |
| **Route 53** | Full AWS integration | More complex |
| **Namecheap** | Simple | No CDN included |

### DNS Setup

```
A Record     @        → Railway IP (or load balancer)
CNAME        www      → jartistmerch.com
CNAME        api      → jartistmerch-backend.railway.app
CNAME        assets   → d123456.cloudfront.net
```

### SSL/TLS

- **Railway**: Automatic via Let's Encrypt
- **CloudFront**: Automatic
- **Custom domain**: CNAME to Railway (they handle SSL)

---

## Monitoring & Observability

### MVP Monitoring

| Tool | Purpose |
|---|---|
| **Railway Logs** | Application logs, errors |
| **Railway Metrics** | CPU, memory, request volume |
| **UptimeRobot** | Ping monitoring, alert if down |

### Production Monitoring (Phase 2+)

| Tool | Purpose |
|---|---|
| **Sentry** | Error tracking, stack traces |
| **Grafana** | Custom dashboards |
| **Prometheus** | Metrics collection |

---

## Security

### Infrastructure Security

- **HTTPS everywhere**: Railway + CloudFront enforce
- **Secrets**: Railway environment variables (encrypted at rest)
- **Database**: Railway managed, no public access
- **CORS**: Whitelist only allowed origins
- **Rate limiting**: At API gateway level

### Application Security

- **JWT tokens**: 1-hour expiry, refresh tokens
- **Password hashing**: bcrypt (cost 12)
- **Bank info encryption**: AES-256-GCM
- **Stripe webhooks**: Signature verification
- **Input validation**: Every endpoint

### Data Privacy

- **PCI**: No card data stored (Stripe tokens only)
- **PII**: Minimize storage, encryption at rest
- **GDPR**: Soft deletes, export capability

---

## Cost Estimation (MVP)

> ⚠️ **MVP NOTE**: Using free tiers for initial validation. Costs shown are for when we need to upgrade.

### Railway

| Resource | Usage | Cost |
|---|---|---|
| Backend (Go) | 1 instance, $5/month plan | $5 |
| Frontend (static) | 1 instance, $5/month plan | $5 |
| Postgres | Starter tier | $5 |
| **Total** | | **$15/month** |

### AWS (Optional - only if needed)

| Resource | Usage | Cost |
|---|---|---|
| S3 (10GB) | Storage | ~$2/month |
| CloudFront | CDN for assets | ~$5/month |
| Route 53 | 1 hosted zone | $0.50/month |
| **Total** | | **$7.50/month** |

### Third-Party Services

| Service | MVP Choice | When to Upgrade |
|---|---|---|
| Stripe | Transaction fees (2.9% + 30¢) | No upgrade - always pay per transaction |
| TaxJar | Use Printful built-in for MVP | When compliance requires proper service |
| Printful/Printify | Pay per order | No upgrade - cost scales with sales |

> **Strategy**: Start free, upgrade when justified by volume. Don't spend money until making money.

---

## Scaling Considerations

### Phase 1 → Phase 2

**When to scale:**
- >100 orders/day
- >10 artists
- >50k visitors/month

**What to change:**
- Upgrade Railway plan
- Add Redis for caching (session, cart)
- Consider read replicas for Postgres
- CDN for static assets

### Phase 2 → Phase 3

**What changes:**
- Kubernetes (EKS) instead of Railway
- Multi-region database (Aurora)
- Background job processing (SQS)
- Full observability stack

---

## Backup & Recovery

### Railway Postgres

- Automatic daily backups
- Point-in-time recovery
- 7-day retention

### Manual Backup (Critical Data)

```bash
# Export critical data weekly
pg_dump -h host -U user dbname > backup.sql

# Store in S3
aws s3 cp backup.sql s3://jartistmerch-backups/
```

---

## Related Documents

| Document | Purpose |
|---|---|
| `01-architecture.md` | System architecture |
| `02-features.md` | Feature definitions and scope |
| `03-database-journeys.md` | Data model and user flows |
| `04-api-endpoints.md` | API endpoint specifications |
| `06-third-party-integrations.md` | External service integration specs |

---

## Change Log

| Date | Version | Changes |
|---|---|---|
| 2026-06-02 | 0.1 | Initial draft |