# Link-Share: Go Migration & Maximum Upgrade Plan

**Status:** Architecture proposal (not an implementation)
**Target branch:** `architecture/go-migration-plan`
**Current production baseline:** Python / Aiogram 3 / PyMongo Async / MongoDB Atlas / aiohttp / Render
**Migration scope:** Maximum upgrade; redesign internal architecture while preserving user-visible capabilities and existing data.

## 1. Executive decision

Rebuild Link-Share as a modular Go application. Preserve the Telegram bot's current product behavior and existing MongoDB records, but replace the monolithic Python runtime and process-local task coordination with explicit application services, durable jobs, idempotent update processing, and observable operations.

Do not perform a flag-day cutover. Build and validate the Go service in parallel, migrate data additively, run staging and shadow checks, then switch the Telegram webhook only after acceptance gates pass. Keep the Python deployment and rollback procedure available until the Go release has operated successfully.

**Performance claims:** No percentage improvement is promised by a language change alone. Establish a Python baseline first, then compare Go under the same hardware, MongoDB tier, Telegram API constraints, and workload. Optimize against measured p50/p95/p99 latency, throughput, memory, CPU, and failure/recovery behavior.

## 2. Repository findings that shape this design

Reviewed repository files: `main.py`, `about.py`, `requirements.txt`, and `README.md`.

- The core application is concentrated in a large `main.py`; `about.py` contains the About text renderer.
- Telegram integration uses Aiogram 3, HTML formatting, inline/reply keyboards, native chat picker, callbacks, chat-member updates, and Telegram invite-link APIs.
- MongoDB database defaults to `link_share`; documented collections are `chats`, `settings`, `issued_links`, `owner_ui`, and `users`.
- Current behavior includes per-chat deep-link codes, fresh single-member public invite links, private-chat join-request links, two-minute expiry, revocation after join/approval, expiry retries, owner settings, custom start/post media and captions, broadcasts, and pinned broadcasts.
- Current expiry and broadcast coordination uses in-memory asyncio task maps. Expiry records are restored from MongoDB at process startup, but a process restart interrupts in-flight timers until recovery.
- The broadcast recipient list is currently stored as one comma-separated string in the `users` document with `_id: "all"`. Startup also deletes other documents in that collection. This must not be carried into the new design.
- The webhook handler processes an update inline and returns HTTP 500 on processing exceptions. There is no durable ingress queue or update-idempotency layer in the current flow.
- `WEBHOOK_SECRET` currently has a random per-process fallback. Production should require a stable configured secret so a restart cannot silently desynchronize the configured Telegram webhook secret.
- Health endpoints currently ping MongoDB; add separate liveness and readiness checks.
- README notes the current Render Free service can sleep. Reliable time-sensitive expiry processing requires an always-on deployment.

This is a source review, not a production load test or a live MongoDB data audit. Existing collection contents, indexes, traffic volume, Render resource limits, and Telegram bot settings must be verified before cutover.

## 3. Goals and non-goals

### Goals

1. Preserve all existing user-facing bot capabilities and command/callback flows.
2. Preserve existing deep-link codes and chat mappings.
3. Preserve invite-expiry semantics and make expiry/retry work across restarts and multiple replicas.
4. Replace process-local state with durable, coordinated state.
5. Make owner authorization centralized and testable.
6. Improve throughput and resource efficiency where benchmarks show a real bottleneck.
7. Add observability, operational controls, automated tests, and repeatable deployment.
8. Support horizontal scaling without duplicate broadcasts, duplicate invite revocation, or duplicate update side effects.

### Non-goals for the first Go release

- Replacing Telegram or MongoDB.
- Changing the public bot UX or requiring users to recreate deep links.
- Introducing microservices prematurely. Start with a modular monolith and separately deployable worker role using the same Go codebase.
- Guaranteeing exact-millisecond invite revocation; Telegram API delivery and rate limits remain external constraints.
- Claiming a fixed percentage performance gain before benchmark results exist.

## 4. Target architecture

Use a **modular monolith** with two runtime roles built from one Go codebase:

- **API / webhook role:** HTTP health endpoints, Telegram webhook verification, durable update ingestion.
- **Worker role:** Telegram update processing, invite-expiry jobs, retry jobs, and broadcast jobs.

A single-process mode may be supported for local development, but production should run the webhook and worker roles as always-on services. Scale each role independently only after load testing.

```text
Telegram Bot API
      |
      v
Go Webhook/API  ---- /livez, /readyz, /metrics
      |
      | validate secret + persist update (unique update_id)
      v
MongoDB durable inbox / job records
      |
      v
Go Workers
  |       |          |             |
  v       v          v             v
Bot      Invite     Broadcast     Retry / DLQ
updates  lifecycle  delivery      handling
  |       |          |
  +-------+----------+
          |
          v
     MongoDB Atlas
          |
          +---- optional Redis/Valkey cache and rate-limit counters
          |
          v
Telegram Bot API
```

### Key design decisions

- MongoDB remains the source of truth for chats, settings, users, issued invites, and durable job state.
- Persist incoming Telegram updates before acknowledging the webhook. Enforce a unique index on `update_id`; duplicate deliveries must not repeat side effects.
- Workers claim jobs with atomic state transitions and lease expiry. A crashed worker's lease can be reclaimed.
- Make side-effecting handlers idempotent. Where Telegram API calls cannot be made transactionally with MongoDB, persist intent/state first, use deterministic job IDs, and reconcile uncertain outcomes.
- Use Redis/Valkey only as an optional acceleration layer (cache, distributed rate limits, short-lived coordination). Do not make it the only copy of invite expiry or broadcast state.
- Start with one Go service repository and clear package boundaries. Avoid splitting into multiple microservices until independent scaling or ownership justifies it.

## 5. Proposed Go project layout

```text
.
├── cmd/
│   ├── api/main.go
│   └── worker/main.go
├── internal/
│   ├── app/                 # dependency wiring and lifecycle
│   ├── config/              # validated environment configuration
│   ├── telegram/
│   │   ├── client/          # Bot API client adapter
│   │   ├── webhook/         # secret validation and update decoding
│   │   ├── handlers/        # command, callback, membership handlers
│   │   └── keyboards/       # keyboards and callback payloads
│   ├── auth/                # owner authorization
│   ├── chat/                # chat registry and deep-link codes
│   ├── invite/              # create, expire, revoke, reconcile
│   ├── settings/            # start/post/about settings
│   ├── broadcast/           # durable recipient fan-out and progress
│   ├── user/                # user registration and preferences
│   ├── jobs/                # job claim, lease, retry, dead-letter
│   ├── store/mongodb/       # repositories and indexes
│   ├── observability/       # logs, metrics, tracing
│   └── httpapi/             # health and metrics endpoints
├── migrations/
│   ├── README.md
│   └── versioned migration runners
├── deploy/
│   ├── Dockerfile
│   └── render.yaml          # add only after service names/secrets are confirmed
├── docs/
│   ├── GO_MIGRATION_PLAN.md
│   └── RUNBOOK.md
├── tests/
│   ├── integration/
│   └── contract/
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

Use interfaces at external boundaries (Telegram API, repositories, clock, job queue) to make behavior testable. Avoid excessive interfaces for simple internal functions.

## 6. Functional module plan

| Module | Responsibilities |
|---|---|
| Telegram adapter | API calls, update decoding, webhook/polling for local development |
| Auth | Owner ID parsing, centralized authorization, owner command scopes |
| Chat registry | Add/replace/deactivate chat, uniqueness, title updates, deep-link lookup |
| Invite lifecycle | Create correct public/private invite, persist expiry, revoke on join/approval, retry |
| Settings | Start text, About visibility, media, caption, buttons, post configuration |
| Owner UI state | Durable panel/prompt/picker state; expiry/cleanup policy |
| User registry | One document per Telegram user; broadcast eligibility |
| Broadcast | Durable campaign, recipient snapshots, pacing, per-recipient outcomes, cancellation |
| Jobs | Atomic claim, lease heartbeat, retry schedule, dead-letter and recovery |
| Observability | Structured logs, metrics, traces, health/readiness |

Keep the current command names and callback payloads during the first migration release unless a contract test proves a safe replacement. The existing `/setttings` spelling should be preserved initially for compatibility; any corrected alias should be additive, not a breaking rename.

## 7. MongoDB data model and migration

### Existing collections

Keep current collections readable during migration:

- `chats`
- `settings`
- `issued_links`
- `owner_ui`
- `users`

### Target additions / changes

1. **users:** migrate from the single `{_id: "all", id: "id1, id2, ..."}` record to one record per Telegram user, e.g. `{_id: <telegram_user_id>, first_seen_at, last_seen_at, is_blocked, broadcast_status}`. Do not delete the legacy record until reconciliation and rollback windows close.
2. **telegram_updates:** store update ID, payload, received time, processing state, attempt count, lease owner/expiry, and last error. Unique index on `update_id`.
3. **jobs:** durable expiry, retry, and broadcast work items with type, status, run_at, attempts, lease, idempotency key, and timestamps. Index by status/run_at and lease expiry.
4. **broadcasts / broadcast_recipients:** campaign metadata and one outcome per recipient. Unique index on campaign + user ID.
5. **issued_links:** retain current fields and IDs initially; add explicit lifecycle state and idempotency metadata only through additive migrations.
6. **owner_ui:** keep durable UI state but add owner-scoped TTL/cleanup metadata where safe. Do not TTL-delete state required to finish a pending workflow.

### Migration rules

- Back up the database and test restore before any migration.
- Build an idempotent migration command with dry-run, report-only, apply, and verify modes.
- Backfill users by parsing the legacy comma-separated IDs, validating positive integer IDs, and upserting per-user documents.
- Keep the legacy users document untouched through the rollback window.
- Create new indexes before switching application reads/writes. Detect and report duplicates before adding unique indexes.
- Never rewrite or regenerate existing chat deep-link codes.
- Preserve invite records and expiry timestamps; do not revoke all outstanding invites as a migration side effect.
- Record migration version and counts; verify source count, target count, duplicates, malformed IDs, and sample records.
- Use additive schema evolution and support old/new readers during the transition.

## 8. Reliability, concurrency, and security

### Invite expiry

- Persist expiry job when an invite is created.
- Telegram's own `expire_date` remains the first line of defense; the worker handles explicit revocation and cleanup.
- On membership update, atomically transition the matching invite/job to revocation requested; cancel or complete the expiry job safely.
- Use a lease-based worker so two replicas cannot concurrently own the same job.
- Retry transient Telegram errors with bounded exponential backoff + jitter; classify already-expired/already-revoked as successful terminal outcomes.
- Keep failed work visible in a dead-letter state and alert owners/operators. Do not silently delete a failed revocation record.
- Add a reconciliation worker for overdue active invites and expired leases.

### Broadcasts

- Snapshot eligible recipients at campaign creation.
- Persist one recipient record per user and process with a configurable global/per-bot rate limiter.
- Respect Telegram rate limits and retry-after responses; do not hard-code a fixed sleep as the only rate-control mechanism.
- Persist delivered/failed/blocked outcomes and progress so restart/cancel does not lose campaign state.
- Avoid unbounded goroutines. Use a bounded worker pool and context cancellation.
- Pinning is a separate outcome from delivery.

### Security

- Require `BOT_TOKEN`, owner IDs, MongoDB URI, and a stable `WEBHOOK_SECRET` through validated secret configuration.
- Never log tokens, database URIs, full invite URLs, or raw user payloads containing personal data.
- Validate webhook secret header with constant-time comparison.
- Centralize owner authorization; default-deny every owner-only command and callback.
- Validate URLs (http/https only; reject credentials and malformed hosts) and Telegram text lengths/entities.
- Add per-user and per-owner action limits, broadcast safeguards, and audit events for owner mutations.
- Use least-privilege MongoDB credentials and TLS.
- Keep secrets in Render secret environment variables; never commit `.env` files.

## 9. Performance and observability plan

### Baseline first

Before implementation, record the current service's resource limits and collect representative measurements:
- update handling p50/p95/p99 latency
- webhook response latency and non-2xx rate
- MongoDB operation latency and pool saturation
- invite create/revoke success and delay from expiry
- broadcast throughput, retry count, and Telegram rate-limit responses
- CPU, RSS memory, restart count, and cold-start time

### Go release targets (initial engineering SLOs, validate against real traffic)

- No lost accepted Telegram updates after a webhook 2xx response.
- No duplicate business side effects for duplicate update IDs.
- Durable invite expiry survives API/worker restarts.
- Readiness fails when required dependencies are unavailable; liveness does not fail merely because MongoDB has a temporary outage.
- Establish p95/p99 targets only after baseline traffic and hosting tier are known.
- Compare Go and Python under identical load; report throughput and resource deltas with confidence intervals and test conditions.

### Metrics

Expose low-cardinality metrics such as:
- `telegram_updates_received_total`, `telegram_updates_processed_total`, `telegram_updates_failed_total`
- `webhook_request_duration_seconds`
- `jobs_pending`, `jobs_retried_total`, `jobs_dead_lettered_total`, `job_lag_seconds`
- `invite_revoke_duration_seconds`, `invite_revoke_failures_total`
- `broadcast_recipients_total`, `broadcast_delivery_total`
- MongoDB pool/operation metrics, process CPU, and memory

Use structured JSON logs with correlation IDs (update ID, job ID, campaign ID); redact secrets and user-identifying payload fields. Add OpenTelemetry tracing after the basic metrics/logging pipeline is stable.

## 10. Test strategy and acceptance gates

### Automated tests

- Unit tests for owner authorization, URL validation, text length/entity handling, deep-link code generation, invite state transitions, retry classification, and broadcast pacing.
- Contract tests for Telegram update payloads and callback data.
- Repository integration tests against a disposable MongoDB instance.
- Migration tests using fixtures representing actual legacy document shapes.
- Concurrency tests proving a job is claimed by only one worker at a time.
- Failure-injection tests for process restart, MongoDB outage, Telegram 429/5xx, duplicate webhook delivery, and expired leases.
- End-to-end tests for every owner/public user journey.

### Release acceptance checklist

- [ ] Existing deep-link codes resolve to the same chats.
- [ ] Public and private invite behavior matches current behavior.
- [ ] Two-minute expiry is set at Telegram and persisted.
- [ ] Join/approval triggers revocation and expiry job completion.
- [ ] Expiry retries survive process restart and replica changes.
- [ ] All owner commands, callback menus, settings, media, and prompts work.
- [ ] Broadcast and pinned broadcast report durable per-user outcomes.
- [ ] Existing settings and media file IDs remain readable.
- [ ] Legacy users are fully backfilled and verified.
- [ ] Duplicate Telegram updates produce no duplicate side effects.
- [ ] Secrets are stable, validated, and absent from logs.
- [ ] Liveness/readiness and alerting work.
- [ ] Load and soak tests pass on the intended Render plan.
- [ ] Rollback has been rehearsed against a database backup.

## 11. Phased implementation roadmap

| Phase | Deliverables | Exit gate |
|---|---|---|
| 0. Discovery & baseline | Confirm branch/head, actual Atlas indexes/data shape, Render resources, bot settings, workload baseline | Inventory and backup/restore rehearsal complete |
| 1. Go foundation | Go module, config validation, logging, Mongo client, HTTP health, Docker build, CI | Build, lint, unit tests and container startup pass |
| 2. Domain + persistence | Repository interfaces, schemas, indexes, versioned migration tool, legacy users backfill | Migration dry-run/apply/verify passes on staging clone |
| 3. Telegram core | Webhook verification, durable inbox, idempotent update dispatcher, commands/callback adapters | Duplicate and retry contract tests pass |
| 4. Core product features | Chat registry, deep links, invite creation, join handling, expiry/revoke workers | Existing public/private invite journeys pass E2E |
| 5. Owner experience | Start/About/settings, media/caption/button flows, persistent UI state | Owner workflow regression suite passes |
| 6. Broadcast + hardening | Durable campaigns, rate limiter, cancellation, audit logs, abuse controls | Restart/rate-limit/failure tests pass |
| 7. Staging + shadow | Parallel Go deployment, non-side-effect shadow validation, load/soak tests | Metrics and functional parity accepted |
| 8. Cutover | Pause Python writes, final migration/reconciliation, switch webhook to Go, monitor | No data loss; operational SLOs met |
| 9. Stabilization | Fix production findings, remove temporary compatibility code only after rollback window | Owner sign-off and backup retention confirmed |

Do not run Python and Go as simultaneous active webhook consumers for the same bot. Shadow mode must not issue invites, send messages, revoke links, or otherwise create Telegram side effects.

## 12. Deployment and rollback

### Render deployment

- Use an always-on paid service for the worker and webhook API; a sleeping service cannot guarantee prompt expiry processing.
- Deploy the API and worker from the same image with distinct start commands or role flags.
- Configure persistent stable secrets and a private MongoDB connection.
- Configure HTTP health-check path to `/readyz` for readiness, while retaining `/livez` for process liveness.
- Use graceful shutdown: stop accepting new work, finish or release leases, close MongoDB and Telegram clients.
- Pin Go toolchain and module versions; build reproducibly in Docker.

### Cutover sequence

1. Take and verify a MongoDB backup.
2. Deploy Go in staging and complete migration verification.
3. Stop Python update intake and background work in a controlled maintenance window.
4. Run final additive migration and reconcile active invite expiry records.
5. Configure Telegram webhook to the Go API using the stable webhook secret.
6. Start Go workers and verify health, update processing, invite lifecycle, and owner flows.
7. Keep Python artifact and previous configuration available for rollback.

### Rollback

- Stop Go workers first to prevent concurrent side effects.
- Restore webhook to Python and the matching stable secret/configuration.
- Do not roll back MongoDB schema destructively. Go migrations must be additive; Python must continue to read the legacy collections.
- If Go has written new records, use compatibility readers or a documented reverse-sync before Python resumes.
- Never delete new job/update records during rollback until their outcomes are reconciled.

## 13. Open decisions before implementation

These are operational facts to verify, not blockers to the proposed architecture:

1. Actual Atlas document counts, indexes, duplicate keys, and active invite records.
2. Current Render service plan, instance size, deployment config, and whether a second always-on worker service is affordable.
3. Typical and peak update volume, user count, and broadcast audience size.
4. Whether Redis/Valkey is available and justified; MongoDB-backed durable jobs are the default until measurements show a need.
5. Whether any bot tokens beyond the documented single-token deployment are actively used.
6. Required maintenance window and acceptable rollback window.

## 14. Definition of done

The migration is complete when the Go implementation has feature parity, the old data is verified, durable jobs and idempotent update processing are proven under failure tests, security and monitoring are operational, load tests show measured improvements or a documented neutral result, and the rollback window has closed with owner approval.

**Final recommendation:** Build a modular Go monolith with a durable MongoDB inbox/job system first. Add Redis/Valkey only where benchmarks justify it. This provides the strongest reliability and scalability upgrade without introducing unnecessary distributed-system complexity.
