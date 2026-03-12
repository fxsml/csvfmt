# Architecture: Flea Market App

## Tech Stack

- **Language**: Go
- **Architecture**: Hexagonal (Ports & Adapters)
- **Communication**: Event-driven via NATS (lightweight, Go-native, perfect fit)
- **API Gateway**: REST/gRPC → clients
- **Database**: PostgreSQL (main) + Redis (cache, sessions, geo)
- **Search**: Meilisearch (lightweight alternative to Elastic)
- **Storage**: S3-compatible (MinIO for dev, S3 for prod)
- **Mobile**: Flutter or React Native (separate repo)

---

## High-Level Overview

```
                    ┌──────────────┐
                    │   Clients    │
                    │ Mobile / Web │
                    └──────┬───────┘
                           │
                    ┌──────▼───────┐
                    │  API Gateway │
                    │   (Go/Chi)   │
                    └──────┬───────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼─────┐
    │  Listing  │   │   User    │   │   Event   │
    │  Service  │   │  Service  │   │  Service  │
    └─────┬─────┘   └─────┬─────┘   └─────┬─────┘
          │                │                │
          └────────────────┼────────────────┘
                           │
                    ┌──────▼───────┐
                    │    NATS      │
                    │  (Message    │
                    │    Bus)      │
                    └──────┬───────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼─────┐
    │   Chat    │   │  Payment  │   │ Notific.  │
    │  Service  │   │  Service  │   │  Service  │
    └───────────┘   └───────────┘   └───────────┘
```

---

## Services (Bounded Contexts)

### 1. User Service
- Registration, login (email, social)
- Profile (bio, neighborhood, avatar)
- Identity verification (local sellers)
- Reputation / trust score

### 2. Listing Service
- CRUD for items (title, description, photos, price, category)
- Sell modes: `ship`, `local_pickup`, `flea_market`
- Geo-tagged listings (PostGIS)
- "Stöber-Modus" feed (discovery/browse)

### 3. Event Service
- Create/join flea market events
- Event = location + date + time + organizer + participants
- Stall booking / check-in
- Event discovery (nearby, upcoming)

### 4. Chat Service
- 1:1 messaging between buyer & seller
- Haggle mode (structured offer/counter-offer)
- WebSocket for real-time
- Message persistence

### 5. Payment Service
- PayPal integration (native)
- In-app wallet (balance from sales)
- Escrow for shipped items
- Cash confirmation for meetups
- (Future: digital prepaid card)

### 6. Notification Service
- Push notifications (FCM/APNs)
- Email (transactional)
- In-app notifications
- Listens to events from all services via NATS

### 7. Search Service
- Full-text search (Meilisearch)
- Geo search (items near me)
- Filters (category, price, distance, sell mode)
- Indexer subscribes to listing events via NATS

### 8. Gallery Service (Artists)
- Artist profiles with portfolio/gallery view
- Full-screen image browsing (not grid thumbnails)
- Exhibition events (open studio, art market)
- Categories: paintings, prints, sculpture, handmade crafts
- Extends Listing Service (art is a listing with gallery metadata)

### 9. Live Video Service
- Livestream selling (seller shows items in real-time, viewers buy)
- WebRTC or HLS-based streaming
- Live chat overlay during stream
- "Claim" button — instant purchase during stream
- Stream recording + replay with buy option
- Schedule upcoming streams (integrated with Event Service)
- Tech: MediaSoup/Pion (Go WebRTC) or LiveKit for managed infra

---

## Hexagonal Architecture (per service)

```
         ┌─────────────────────────────────────────┐
         │              Service                     │
         │                                          │
         │   ┌──── Driving Ports ────┐              │
         │   │  (inbound)            │              │
         │   │                       │              │
  HTTP ──┼──►│  HTTPHandler          │              │
         │   │  NATSSubscriber       │              │
  NATS ──┼──►│  GRPCHandler          │              │
         │   │                       │              │
         │   └───────────┬───────────┘              │
         │               │                          │
         │        ┌──────▼──────┐                   │
         │        │   Domain    │                   │
         │        │   (Core)    │                   │
         │        │             │                   │
         │        │  Entities   │                   │
         │        │  UseCases   │                   │
         │        │  Rules      │                   │
         │        └──────┬──────┘                   │
         │               │                          │
         │   ┌───────────▼───────────┐              │
         │   │  Driven Ports         │              │
         │   │  (outbound)           │              │
         │   │                       │              │
         │   │  Repository (iface) ──┼──► Postgres  │
         │   │  MessageBus (iface) ──┼──► NATS      │
         │   │  FileStore  (iface) ──┼──► S3        │
         │   │  PaymentGW  (iface) ──┼──► PayPal    │
         │   └───────────────────────┘              │
         └─────────────────────────────────────────┘
```

Every service follows this structure. The domain core has **zero** external dependencies.

---

## Project Layout (per service)

```
services/
└── listing/
    ├── cmd/
    │   └── main.go                 # entrypoint, wire it all up
    ├── domain/
    │   ├── listing.go              # entity
    │   ├── listing_service.go      # use cases (business logic)
    │   └── ports.go                # interfaces (Repository, MessageBus, etc.)
    ├── adapters/
    │   ├── http/
    │   │   └── handler.go          # driving: HTTP handlers
    │   ├── nats/
    │   │   ├── publisher.go        # driven: publish events
    │   │   └── subscriber.go       # driving: consume events
    │   ├── postgres/
    │   │   └── repository.go       # driven: DB queries
    │   └── s3/
    │       └── filestore.go        # driven: image upload
    └── listing_test.go             # domain tests (no infra needed)
```

---

## Messaging (NATS)

### Why NATS over Kafka/RabbitMQ?
- Written in Go, feels native
- Stupid simple to run (single binary)
- JetStream for persistence when needed
- Request/Reply for sync calls between services
- Pub/Sub for async events
- Tiny footprint — perfect for starting small

### Key Event Flows

```
listing.created  ──►  search-service (index it)
                 ──►  notification-service (notify followers)

listing.sold     ──►  payment-service (trigger escrow release)
                 ──►  notification-service (notify buyer + seller)

event.created    ──►  notification-service (notify nearby users)
                 ──►  search-service (index event)

chat.message     ──►  notification-service (push notification)

user.verified    ──►  listing-service (update seller badge)
```

### Event Format

```go
type Event struct {
    ID        string    `json:"id"`
    Type      string    `json:"type"`      // "listing.created"
    Source    string    `json:"source"`    // "listing-service"
    Data      any       `json:"data"`
    Timestamp time.Time `json:"timestamp"`
}
```

---

## Data Flow Example: "List an item for local pickup"

```
1. User fills form in app
2. POST /api/listings → API Gateway → Listing Service
3. Listing Service:
   a. Validate input (domain rules)
   b. Store in Postgres (via Repository port)
   c. Upload images to S3 (via FileStore port)
   d. Publish "listing.created" to NATS (via MessageBus port)
4. Search Service picks up event → indexes in Meilisearch
5. Notification Service picks up event → notifies nearby users
6. Buyer sees listing in "Stöber-Modus" → chats with seller
7. They agree on meetup → Chat Service records deal
8. They meet, exchange item/cash → both confirm in app
9. Listing Service marks as sold → publishes "listing.sold"
```

---

## Infrastructure (Dev → Prod)

### Dev (docker-compose)
```
- postgres:16
- redis:7
- nats:2 (with JetStream)
- meilisearch
- minio (S3-compatible)
- each service as a Go binary
```

### Prod
- **Kubernetes** or **Fly.io** (start simple)
- **Managed Postgres** (Supabase, Neon, or RDS)
- **NATS cluster** (3 nodes)
- **CloudFlare R2** (S3-compatible, cheap)
- **Meilisearch Cloud** or self-hosted

---

## What to Build First (MVP)

1. **User Service** — register, login, profile
2. **Listing Service** — create/browse items (local pickup only)
3. **Chat Service** — basic messaging
4. **Search Service** — find items near me
5. Skip payment for MVP — cash on meetup is fine
6. Skip events for MVP — add after core works

That's 4 services + NATS + Postgres. Lean start.

---

## Post-MVP Roadmap

### Phase 2: Events & Payment
- **Event Service** — create/join flea market events, stall booking
- **Payment Service** — PayPal integration, in-app wallet, escrow
- **Notification Service** — push notifications via FCM/APNs

### Phase 3: Community, Discovery & Artist Gallery
- **Community Board** — neighborhood discussions, "looking for" posts
- **Stöber-Modus** — swipe-based serendipitous browsing
- **Seller personality profiles** — bio, neighborhood, interests
- **Local business presence** — vintage shops, repair cafes
- **Artist Gallery ("Galerie")** — artists showcase and sell locally, exhibition events

### Phase 3.5: Live Video Selling
- **Livestream selling** — Geddit-style live commerce
- WebRTC/LiveKit streaming with live chat overlay
- "Claim" button for instant purchase during streams
- Stream replay with buy option
- Schedule streams via Event Service

### Phase 4: Live Flea Market Mode (GPS)
- **Inspired by Trueffl**: Real-time GPS features for use AT physical flea markets
- Buyers broadcast "looking for X" requests (geo-fenced, time-limited)
- Sellers at the market respond, GPS shows their stall location on a map
- Live stall map overlay — see all participating sellers at the market
- Check-in system for event participants
- Works as an enhancement to our Event Service (not a standalone tool like Trueffl)
- **Key differentiator vs Trueffl**: integrated into a full marketplace with payment, chat, profiles — not just a companion tool

### Phase 5: Financial Features
- **Digital prepaid card** — spend selling balance anywhere via tap-to-pay
- **Escrow for meetups** — secure payment even for in-person deals
- **Split payments** — buy from multiple sellers at one event
