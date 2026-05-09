# WhatsApp Authentication Migration Plan

## Objective

Replace email-based auth/verification with phone/WhatsApp-based verification in `points-are-bad`, while preserving the existing Redis token + signup URL flow.

This plan is intentionally implementation-ready for follow-on agents.

## Current State (Key Baseline)

- Verification is email-based and asynchronous:
  - `points-are-bad/email/handler.go`
  - `points-are-bad/gateway/authhandlers.go` (`/auth/verify`)
- User identity in DB is email-centric:
  - `points-are-bad/internal/db/schema/user.go`
  - `pab-local/tables_create.sql`
- Login uses `email + password`:
  - backend: `points-are-bad/internal/db/auth.go`, `points-are-bad/gateway/authhandlers.go`
  - frontend: `frontend/src/modules/login/LoginForm.tsx`, `frontend/src/lib/requests.ts`
- Admin tooling is email-centric (`search`, `create user`, `reset password`):
  - backend: `points-are-bad/gateway/adminhandlers.go`, `points-are-bad/internal/db/admin.go`
  - frontend: `frontend/src/modules/admin/UserAdmin.tsx`, `frontend/src/lib/adminRequests.ts`, `frontend/src/types/user.ts`
- Beans has reusable WhatsApp outbound primitives with whatsmeow:
  - `../beans/whatsappio/client.go`
  - `../beans/whatsappio/messages.go`

## Target End State

- Users are identified by `phone_number` (E.164 digits, no leading `+`) instead of email.
- Login uses `phone_number + password`.
- Signup verification is sent via WhatsApp message (not email).
- Redis token semantics remain: `verification_token -> phone_number` with same expiry.
- Signup URL semantics remain: same tokenized link pattern.
- Outbound WhatsApp send path resolves/uses JID before sending.
- Duplicate verification sends are blocked if phone number already exists in DB.
- A secure internal auth mechanism exists for the Points Are Bad WhatsApp sender client.

---

## Phase 0 - Design Decisions (Do First)

1. **Phone canonical format**
   - Store canonical phone numbers as digits only, country code included, no `+`.
   - Example: `+44 07700 900123` -> `447700900123` (strip non-digits, strip local leading zero after country selection).

2. **JID derivation strategy**
   - Use whatsmeow to resolve/check WhatsApp identity for the canonical phone number.
   - Persist/reuse resolved JID string format: `<digits>@s.whatsapp.net`.
   - If resolution fails or number is not on WhatsApp, return a client-safe error and do not enqueue.

3. **Service ownership**
   - Implement outbound WhatsApp sender in `points-are-bad` (lifted from beans), not a runtime dependency on beans.
   - Keep async queue pattern equivalent to email worker.

4. **Internal service authentication**
   - Add machine auth for any internal endpoint used by WhatsApp client (e.g., `Authorization: Bearer <WHATSAPP_INTERNAL_TOKEN>`).
   - Validate token server-side via constant-time comparison.

---

## Phase 1 - Database Migration

### 1.1 Schema changes

Update schema from email to phone number.

- `users.email` -> `users.phone_number` (`VARCHAR(32)` is sufficient for E.164 digits; keep `UNIQUE NOT NULL`).
- Update bootstrap SQL in `pab-local/tables_create.sql`.
- Update GORM model fields and JSON tags in `points-are-bad/internal/db/schema/user.go`.

### 1.2 Safe migration strategy (recommended)

Use a two-step rollout to avoid hard cutover risk:

1. Add `phone_number` nullable + unique index.
2. Backfill existing users (manual/admin-assisted mapping).
3. Switch code paths to read/write `phone_number`.
4. Enforce `NOT NULL`.
5. Drop `email`.

If environment is disposable, a direct destructive migration is acceptable; otherwise use the two-step strategy.

### 1.3 Data constraints

- Add validation rule in application layer for canonical digits-only format.
- Keep DB uniqueness on canonical value to avoid duplicates due to formatting differences.

---

## Phase 2 - Backend Auth and DB Layer Refactor

### 2.1 Replace email DTOs with phone DTOs

Files:
- `points-are-bad/internal/db/schema/auth.go`
- `points-are-bad/internal/db/schema/user.go`

Changes:
- `EmailAddress` -> `PhoneNumber` request struct (`phone_number`).
- `LoginUser.Email` -> `LoginUser.PhoneNumber`.
- Admin payloads using email should use `phone_number`.

### 2.2 Update DB access methods

Files:
- `points-are-bad/internal/db/auth.go`
- `points-are-bad/internal/db/user.go`
- `points-are-bad/internal/db/userutils.go`
- `points-are-bad/internal/db/admin.go`

Changes:
- `getUserByEmail` -> `getUserByPhoneNumber`.
- `VerifyUserCredentials(ctx, email, password)` -> `(ctx, phoneNumber, password)`.
- `EmailExists` -> `PhoneNumberExists`.
- `verifyNewUser(ctx, username, email)` -> phone-based uniqueness/format validation.
- Admin functions:
  - `UpdatePasswordByEmail` -> `UpdatePasswordByPhoneNumber`
  - Search query `username ~* ? OR email ~* ?` -> `username ~* ? OR phone_number ~* ?`
  - Admin projections return `phone_number`.

### 2.3 Update auth handlers and route behavior

File:
- `points-are-bad/gateway/authhandlers.go`

Changes:
- `loginHandler` binds phone number and calls phone-based credential verification.
- `/auth/verify` accepts `phone_number` and:
  - validates canonical form,
  - checks DB for existing phone number before sending (same anti-duplicate behavior currently done for email),
  - enqueues WhatsApp verification sender.
- `createUserHandler` reads `phone_number` from Redis token payload instead of email.

Preserve:
- token creation, refresh cookie, and response token structure.
- Redis token lifecycle (`set`, `consume on create`).

### 2.4 Update admin handlers

File:
- `points-are-bad/gateway/adminhandlers.go`

Changes:
- Input validation keys switch from `email` to `phone_number`.
- Swagger comments and examples updated accordingly.

---

## Phase 3 - WhatsApp Sender Integration (Lift from Beans)

## 3.1 New package layout in `points-are-bad`

Recommended package: `points-are-bad/whatsapp`

Minimum components:
- `client.go`: whatsmeow client init/connect lifecycle (adapt from `../beans/whatsappio/client.go`)
- `messages.go`: outgoing message structs/queue model (adapt from `../beans/whatsappio/messages.go`)
- `handler.go`: async verification queue worker (parallel to current email handler)
- `service.go`: abstractions/interfaces for testability
- `jid.go`: phone -> JID resolution helper

### 3.2 Required behavior

- Worker `Enqueue(phoneNumber string)` should:
  1. create unique verification token,
  2. `redis.Set(token, phoneNumber, TokenRedisExpTime)`,
  3. resolve JID for phone number,
  4. send WhatsApp message containing signup URL (`config.SignupTokenURL + token`).

- Keep bounded queue behavior and "queue full" error semantics.

### 3.3 Config/env additions

Add config for WhatsApp runtime (names can vary, keep consistent):
- `WHATSAPP_ENABLED`
- `WHATSAPP_AUTH_DB_PATH`
- `WHATSAPP_INTERNAL_TOKEN` (if internal endpoint model is used)
- optional: `WHATSAPP_QUEUE_SIZE`, `WHATSAPP_SEND_TIMEOUT`

### 3.4 Interface compatibility strategy

Current platform expects `EmailVerifier` with `Enqueue(string) error`.

Recommended incremental path:
1. Rename interface to neutral `VerificationSender` (same method signature), or
2. Keep interface name short-term and bind WhatsApp implementation to it.

Either is valid; option 1 is cleaner for long-term maintenance.

### 3.5 Dedicated WhatsApp number authentication (operator runbook)

This must be explicitly implemented and documented so service owners can authenticate the outbound sender identity.

1. **First-time pairing flow (QR)**
   - Start the WhatsApp sender with a persistent auth DB path (SQLite), equivalent to beans `auth.db` behavior.
   - If no session exists, expose QR from whatsmeow `GetQRChannel`.
   - On the dedicated phone number account, open WhatsApp -> Linked Devices -> Link a Device, then scan QR.
   - Mark sender as ready only after `Connected` event.

2. **Session persistence requirements**
   - Persist auth DB on durable storage/volume (not ephemeral container filesystem).
   - Restrict filesystem permissions to the service user.
   - Include auth DB in backup/restore planning (or document re-pair procedure if not backed up).

3. **Re-authentication scenarios**
   - If logged out/session revoked, clear invalid auth state and re-enter QR pairing mode.
   - Emit clear logs/alerts for disconnect/logged-out events so operators can re-pair quickly.

4. **Operational controls**
   - Provide an admin-only command/endpoint to fetch pairing status and trigger pairing mode.
   - Do not expose pairing QR publicly; protect it behind operator-only auth.

5. **Separation from internal API auth**
   - Clarify that WhatsApp QR/session auth proves control of the outbound WhatsApp number.
   - Keep `WHATSAPP_INTERNAL_TOKEN` for service-to-service API authentication as a separate control.

### 3.6 Admin console pairing UX + QR endpoint (required)

Implement a dedicated WhatsApp authentication section in the admin console.

Backend requirements:

1. **Global authenticated state variable**
   - Add process-global WhatsApp auth state on the API service (e.g., `isWhatsAppAuthenticated bool` with mutex/atomic).
   - Initialize state on startup from WhatsApp client session presence/connect status.
   - Update state on WhatsApp events:
     - `Connected` -> `true`
     - `LoggedOut`/session invalidated -> `false`
   - Expose status through a read endpoint.

2. **Admin-only status endpoint**
   - `GET /admin/whatsapp/status`
   - Response example:
     - `{ "authenticated": true }`
     - `{ "authenticated": false }`
   - Must require existing admin auth middleware/guard.

3. **Admin-only QR endpoint**
   - `GET /admin/whatsapp/qr`
   - Behavior:
     - If `authenticated == true`, do not return QR content (`409` or `204` with clear message).
     - If `authenticated == false`, return current pairing QR payload for UI rendering.
   - Suggested payload shape:
     - `{ "qr": "data:image/png;base64,...", "expires_in_seconds": 20 }`
   - Endpoint must never be public; admin auth required.
   - QR payload must not be written to logs.

Frontend requirements:

1. **New admin section: WhatsApp Authentication**
   - Add to admin page (`frontend/src/modules/admin/UserAdmin.tsx` or split module) with:
     - current status badge (`Authenticated` / `Not authenticated`)
     - "Fetch QR" action visible only when not authenticated
     - QR panel for scan instructions

2. **Conditional rendering rule**
   - If status says authenticated, do not request or display QR.
   - If status says not authenticated, allow QR fetch and show it.
   - Poll status periodically while QR is visible; auto-hide QR once authenticated flips true.

3. **API client methods**
   - Add admin request helpers for:
     - `getWhatsAppAuthStatus()` -> `GET /admin/whatsapp/status`
     - `getWhatsAppPairingQR()` -> `GET /admin/whatsapp/qr`

Operational notes:

- Keep dev-mode terminal QR printing optional, but production pairing should use this admin UI flow.
- The global variable is runtime state only; after restart, recompute it from persisted WhatsApp session + live connect outcome.

---

## Phase 4 - Frontend Migration (Phone UX)

### 4.1 Login form changes

Files:
- `frontend/src/modules/login/LoginForm.tsx`
- `frontend/src/types/auth.ts`
- `frontend/src/lib/requests.ts`

Changes:
- Replace email input with:
  - country code selector/input (e.g., `+44`, `+1`, etc.)
  - local phone input
- Normalize before submit:
  - remove non-digits from both fields,
  - strip leading zero(s) from local number,
  - concatenate into canonical digits-only `phone_number`.
- Submit payload: `{ phone_number, password }`.

### 4.2 Signup verification form changes

Files:
- `frontend/src/modules/signup/SignUpForm.tsx`
- `frontend/src/lib/requests.ts`

Changes:
- Replace "Verify Email" UI with "Verify WhatsApp" / "Send WhatsApp code/link".
- Collect country code + phone number with same normalization logic as login.
- Call `/auth/verify` with `phone_number`.
- Update copy: "Verification message sent to WhatsApp".

### 4.3 Admin UI + types

Files:
- `frontend/src/modules/admin/UserAdmin.tsx`
- `frontend/src/lib/adminRequests.ts`
- `frontend/src/types/user.ts`

Changes:
- Display/search by `phone_number` instead of email.
- Password-reset target uses `phone_number`.
- Validation messages updated from email wording to phone wording.

---

## Phase 5 - Internal Authentication for WhatsApp Client

If WhatsApp sender is exposed as a separate process/client, add an internal endpoint contract:

1. **Endpoint**: `POST /internal/whatsapp/verify` (or similar)
2. **Auth**: `Authorization: Bearer <WHATSAPP_INTERNAL_TOKEN>`
3. **Payload**: `{ "phone_number": "447700900123", "verification_token": "..." }` or `{ "phone_number": "..." }` depending on token ownership
4. **Server checks**:
   - token auth valid,
   - phone number exists/does-not-exist based on flow type,
   - rate limit/throttle by phone number.

If WhatsApp sender runs inside API process, this can remain an internal interface call (no HTTP endpoint needed), but still keep a dedicated auth boundary if later externalized.

---

## Phase 6 - Docs, Swagger, and Config Cleanup

Update all email terminology and payload schemas:

- Backend docs:
  - `points-are-bad/docs/swagger.yaml`
  - `points-are-bad/docs/swagger.json`
  - `points-are-bad/docs/docs.go`
- Config docs and README references in root and `pab-local`.
- Remove/replace SES-specific docs once email flow is fully deprecated.

Regenerate swagger after handler/schema updates.

---

## Phase 7 - Testing Plan

## 7.1 Unit tests

- DB/user utils:
  - phone validation/canonicalization
  - uniqueness checks on `phone_number`
- Auth handlers:
  - `/auth/login` with phone
  - `/auth/verify` duplicate behavior
  - `/auth/create` token -> phone path
- WhatsApp handler:
  - queue full behavior
  - Redis set/get/delete logic preserved
  - send called with resolved JID

### 7.2 Integration tests

- Signup end-to-end:
  1. request verify with phone
  2. confirm token cached in Redis
  3. create user with token
  4. token invalid after use
- Login with phone/password returns access + refresh behavior unchanged.
- Admin user listing/search and password reset using phone_number.

### 7.3 Frontend tests/manual QA

- Country code + local number normalization edge cases:
  - leading zero removal (`07700...`)
  - punctuation/spaces stripping
  - empty/invalid country code
- Login and signup happy paths and error states.

---

## Rollout Strategy

1. Deploy DB dual-column migration (if production data exists).
2. Deploy backend with dual-read support (optional safety step).
3. Deploy frontend phone-based forms.
4. Enable WhatsApp sender in production.
5. Validate metrics/logs.
6. Remove email code/config and drop legacy email column.

---

## Risks and Mitigations

- **Phone format inconsistencies** -> enforce canonicalization in frontend + backend + DB uniqueness.
- **WhatsApp delivery failures** -> clear retries/backoff and explicit user-safe errors.
- **JID resolution failures** -> fail fast before token enqueue send confirmation; log with trace IDs.
- **Credential leakage for internal client** -> env-managed secret, rotation process, constant-time compare.
- **Breaking admin tooling** -> migrate admin payloads/UI in same release window as backend changes.

---

## Concrete File Checklist

### Backend

- `points-are-bad/internal/db/schema/user.go`
- `points-are-bad/internal/db/schema/auth.go`
- `points-are-bad/internal/db/user.go`
- `points-are-bad/internal/db/userutils.go`
- `points-are-bad/internal/db/auth.go`
- `points-are-bad/internal/db/admin.go`
- `points-are-bad/gateway/authhandlers.go`
- `points-are-bad/gateway/adminhandlers.go`
- `points-are-bad/gateway/router.go` (only if adding internal routes)
- `points-are-bad/main.go`
- `points-are-bad/internal/platform/config.go`
- `points-are-bad/internal/platform/emailverifier.go` (rename/generalize if chosen)
- `points-are-bad/config/app.go`
- `points-are-bad/config/aws.go` (remove email-only vars when fully cut over)
- `points-are-bad/whatsapp/*` (new package)

### Frontend

- `frontend/src/modules/login/LoginForm.tsx`
- `frontend/src/modules/signup/SignUpForm.tsx`
- `frontend/src/lib/requests.ts`
- `frontend/src/lib/adminRequests.ts`
- `frontend/src/types/auth.ts`
- `frontend/src/types/user.ts`
- `frontend/src/modules/admin/UserAdmin.tsx`

### Infra/Local

- `pab-local/tables_create.sql`
- `README.md` / `pab-local/README.md` env docs
- Swagger generated files under `points-are-bad/docs/`

---

## Definition of Done

- No email-based auth path remains in API or frontend.
- Users can sign up and log in with phone number.
- WhatsApp verification messages are sent successfully using resolved JIDs.
- Redis token + signup URL flow remains unchanged in behavior.
- Admin tools operate on phone number fields.
- Tests and lint pass for backend + frontend.
