# Self-Hosted API: Implementation Guide

Step-by-step guide to deploy the Points Are Bad API on a local machine using Cloudflare Tunnel and a Nix-managed environment. Each step is self-contained and can be executed by an agent with access to this repository and the local machine.

---

## Prerequisites

- **Nix** installed with flakes enabled (`experimental-features = nix-command flakes` in `~/.config/nix/nix.conf`)
- **Docker Desktop** installed and running (Nix cannot install this — it's a GUI app with a Linux VM)
- A domain name (e.g., `pointsarebad.com`) currently managed in AWS Route 53
- A Cloudflare account (free tier)
- WhatsApp sender authentication storage for verification delivery

To verify Nix is ready:
```bash
nix --version  # should output nix 2.x+
```

---

## Phase 1: Cloudflare Account and Domain Setup

### Step 1.1: Add Domain to Cloudflare

1. Log in to [Cloudflare Dashboard](https://dash.cloudflare.com)
2. Click "Add a site" → enter `pointsarebad.com` → select the **Free** plan
3. Cloudflare will scan existing DNS records from Route 53. Confirm they match.
4. Cloudflare provides two nameservers (e.g., `alice.ns.cloudflare.com`, `bob.ns.cloudflare.com`)

### Step 1.2: Migrate Nameservers from Route 53 to Cloudflare

1. Go to AWS Route 53 → **Registered Domains** → `pointsarebad.com` → "Add or edit name servers"
2. Replace the existing nameservers with the two Cloudflare nameservers
3. Wait for propagation (typically ~1 hour, can take up to 48 hours)
4. Cloudflare dashboard will show status "Active" once propagation completes

### Step 1.3: Configure Frontend DNS Records

Once Cloudflare is active, ensure these records exist (Cloudflare usually imports them):

| Name | Type | Value | Proxy |
|------|------|-------|-------|
| `pointsarebad.com` | CNAME or A | Points to Netlify | DNS-only (grey cloud) — Netlify manages TLS |
| `www` | CNAME | Points to Netlify | DNS-only (grey cloud) |

The `api` subdomain record will be created automatically in Phase 2.

---

## Phase 2: Create Cloudflare Tunnel

### Step 2.1: Create the Tunnel

1. Cloudflare Dashboard → Zero Trust → Networks → Tunnels
2. Click "Create a tunnel"
3. Select "Cloudflared" as the connector type
4. Name: `pab-api-prod`
5. Click "Save tunnel"

### Step 2.2: Copy the Tunnel Token

After creation, Cloudflare shows the install command:
```
cloudflared tunnel --no-autoupdate run --token eyJhIjoiZjQ3...very-long-base64-string
```

Copy the token value (everything after `--token `). This becomes the `TUNNEL_TOKEN` in `.env.production`.

### Step 2.3: Configure the Public Hostname

1. In the tunnel configuration → "Public Hostname" tab
2. Click "Add a public hostname"
3. Configure:
   - **Subdomain:** `api`
   - **Domain:** `pointsarebad.com`
   - **Type:** HTTP
   - **URL:** `points-are-bad:8000`
4. Under "Additional application settings" → "HTTP Settings":
   - **No TLS Verify:** Leave unchecked
   - **HTTP Host Header:** Leave blank
5. Save

This automatically creates a proxied CNAME record: `api.pointsarebad.com → <tunnel-id>.cfargotunnel.com`

---

## Phase 3: Configure Cloudflare Security

### Step 3.1: WAF Rules

1. Cloudflare Dashboard → Security → WAF
2. Under "Managed rules", enable:
   - **Cloudflare Managed Ruleset** (on by default)
   - **Cloudflare OWASP Core Ruleset** → Set sensitivity to "Medium"

### Step 3.2: Rate Limiting

1. Cloudflare Dashboard → Security → WAF → Rate limiting rules
2. Create two rules:

**Rule 1: Auth endpoints (strict)**
- If: URI Path contains `/auth/` AND hostname equals `api.pointsarebad.com`
- Rate limit: 20 requests per 1 minute per IP
- Action: Block for 60 seconds
- Response: 429 with body `{"error": "Rate limit exceeded"}`

**Rule 2: General API (moderate)**
- If: Hostname equals `api.pointsarebad.com`
- Rate limit: 200 requests per 1 minute per IP
- Action: Block for 60 seconds
- Response: 429 with body `{"error": "Rate limit exceeded"}`

### Step 3.3: Bot Management

1. Cloudflare Dashboard → Security → Bots
2. Enable "Bot Fight Mode" (free tier)

### Step 3.4: SSL/TLS

1. SSL/TLS → Overview → Set to **Full (strict)**
2. SSL/TLS → Edge Certificates:
   - "Always Use HTTPS": ON
   - "Minimum TLS Version": 1.2

---

## Phase 4: Local Environment Setup (Nix)

### Step 4.1: Enter the Nix Development Shell

```bash
cd pab-local
nix develop
```

On first run, Nix downloads and builds pinned dependencies (~1-2 minutes). Subsequent entries are instant.

You'll see:
```
Points Are Bad — Local Deployment Shell
========================================

Available commands:
  pab-preflight  — Check all prerequisites are met
  pab-init-env   — Generate .env.production with random secrets
  pab-deploy     — Build and start the full stack
  pab-teardown   — Stop the stack (preserves data)
  pab-logs       — Tail logs (optionally: pab-logs <service>)
  pab-status     — Show container status and health
  pab-backup     — Dump PostgreSQL to backups/
```

**Optional: Auto-activate with direnv.**
If you have `direnv` installed and hooked into your shell:
```bash
cd pab-local
direnv allow
```
The Nix shell activates automatically whenever you enter the directory.

### Step 4.2: Run Preflight Checks

```bash
pab-preflight
```

Expected output:
```
==> Running preflight checks...
  OK: Docker daemon running (29.x.x)
  OK: Docker Compose 5.x.x
WARN: .env.production not found
      Run 'pab-init-env' to generate one with random secrets

All preflight checks passed.
```

If Docker is not running, start Docker Desktop first.

### Step 4.3: Generate Environment File

```bash
pab-init-env
```

This creates `.env.production` with:
- Cryptographically random database password
- Cryptographically random Redis password
- Cryptographically random JWT access/refresh token secrets
- Placeholder for `TUNNEL_TOKEN`
- WhatsApp verification defaults
- Default domain values

### Step 4.4: Configure Secrets

Edit `.env.production` and fill in:

1. **`TUNNEL_TOKEN`** — paste the token from Phase 2, Step 2.2
2. **`WHATSAPP_ENABLED`** — set `true` in environments where WhatsApp sender is configured
3. **`WHATSAPP_AUTH_HOST_DIR`** — host directory where WhatsApp auth DB is persisted (survives container rebuilds/`down -v`)
4. **`WHATSAPP_AUTH_DB_PATH`** — in-container path for WhatsApp auth session DB (default `/var/lib/pab/whatsapp/auth.db`)
5. **`WHATSAPP_INTERNAL_TOKEN`** — internal API token for trusted machine calls
6. **`FRONTEND_DOMAIN`** — the exact origin URL of your frontend (e.g., `https://pointsarebad.com`)
7. **`TOP_LEVEL_DOMAIN`** — cookie domain with leading dot (e.g., `.pointsarebad.com`)
8. **`WEB_HOST_NAME`** — same as `FRONTEND_DOMAIN`

`WHATSAPP_AUTH_HOST_DIR` is bind-mounted into the API container, so linked-device authentication persists independently of Docker volumes.
To intentionally force re-auth from disk, delete the contents of this host directory or use the admin reset action in the frontend.

All other values (database passwords, JWT secrets) were auto-generated and can be left as-is.

---

## Phase 5: Deploy

### Step 5.1: Start the Stack

```bash
pab-deploy
```

This command:
1. Runs preflight checks (Docker running, env file valid, tunnel token set)
2. Builds the Go API Docker image
3. Starts all containers (Postgres → Redis → API → cloudflared)
4. Waits for health checks
5. Verifies tunnel connectivity

Expected final output:
```
SUCCESS: Tunnel connected to Cloudflare edge

==> Stack is running.

Commands: pab-logs, pab-teardown, pab-status
```

### Step 5.2: Verify Deployment

```bash
pab-status
```

Shows container health and local API reachability.

---

## Phase 6: Frontend Configuration

### Step 6.1: Netlify Environment Variables

In Netlify → Site settings → Environment variables, set:

```
NEXT_PUBLIC_API_HOST=https://api.pointsarebad.com
NEXT_PUBLIC_CLIENT_HOST=https://pointsarebad.com
NEXT_PUBLIC_NULL_PREDICTION_PENALTY=10
```

If your domain is literally `pointsarebad.com`, these match the defaults in `frontend/src/lib/constants.ts` and no Netlify configuration is needed.

### Step 6.2: Redeploy Frontend

Trigger a redeploy on Netlify (or push a commit) so the environment variables take effect.

---

## Phase 7: Verification

### Step 7.1: Test API via Cloudflare

```bash
# Health check
curl -v https://api.pointsarebad.com/healthz

# Verify Cloudflare headers present
curl -I https://api.pointsarebad.com/healthz
# Should include: cf-ray, server: cloudflare
```

### Step 7.2: Test Auth Flow

```bash
curl -X POST https://api.pointsarebad.com/auth/login \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "447700900000", "password": "wrong"}'
# Expected: 401 (confirms API is reachable and processing requests)
```

### Step 7.3: Test Rate Limiting

```bash
for i in $(seq 1 25); do
  echo "Request $i: $(curl -s -o /dev/null -w '%{http_code}' \
    https://api.pointsarebad.com/auth/login -X POST \
    -H 'Content-Type: application/json' -d '{}')"
done
# Expected: first ~20 return 400/401, last ~5 return 429
```

### Step 7.4: End-to-End Browser Test

1. Open your frontend in a browser
2. Open DevTools → Network tab
3. Attempt to log in
4. Verify requests go to `https://api.pointsarebad.com` with valid responses
5. Check refresh token cookie is set on the correct domain

---

## Daily Operations

All commands assume you're in the Nix shell (`nix develop` or auto-activated via direnv from `pab-local/`).

| Task | Command |
|------|---------|
| Start the stack | `pab-deploy` |
| Stop the stack | `pab-teardown` |
| View all logs | `pab-logs` |
| View specific service logs | `pab-logs cloudflared` or `pab-logs points-are-bad` |
| Check health | `pab-status` |
| Backup database | `pab-backup` |
| Rebuild after code changes | `pab-deploy` (rebuilds automatically) |

---

## Troubleshooting

### Tunnel won't connect

```bash
pab-logs cloudflared
```

Common causes:
- **Invalid token:** re-copy from Cloudflare dashboard
- **Firewall blocking outbound HTTPS (443):** cloudflared needs outbound access
- **DNS resolution failure:** container needs internet access

### API returns 502 from Cloudflare

Cloudflare reached the tunnel but the API didn't respond:

```bash
pab-status                    # Check container health
pab-logs points-are-bad       # Check API logs
```

### CORS errors in browser

- `FRONTEND_DOMAIN` in `.env.production` must exactly match the browser's `Origin` header (including `https://`, no trailing slash)
- Cloudflare's "Browser Integrity Check" can interfere — disable if needed (Security → Settings)

### Cookies not being set

- `TOP_LEVEL_DOMAIN` must start with a dot (e.g., `.pointsarebad.com`)
- Frontend and API must share a parent domain
- "Always Use HTTPS" must be ON in Cloudflare (cookies with `Secure` flag require HTTPS)

### Preflight fails: Docker not found

Install Docker Desktop from https://www.docker.com/products/docker-desktop/ — Nix cannot provide this.

---

## Summary Checklist

| # | Action | Where | One-time? |
|---|--------|-------|-----------|
| 1 | Install Nix with flakes | Local machine | Yes |
| 2 | Install Docker Desktop | Local machine | Yes |
| 3 | Add domain to Cloudflare, migrate nameservers | Cloudflare + Route 53 | Yes |
| 4 | Create tunnel, copy token | Cloudflare Zero Trust | Yes |
| 5 | Configure WAF + rate limiting | Cloudflare Dashboard | Yes |
| 6 | `nix develop` then `pab-init-env` | `pab-local/` | Yes |
| 7 | Edit `.env.production` (tunnel token, WhatsApp envs) | `pab-local/` | Yes |
| 8 | `pab-deploy` | `pab-local/` | Each start |
| 9 | Set Netlify env vars, redeploy | Netlify Dashboard | Yes |
| 10 | Test end-to-end | Browser + curl | Once |

Total setup time: ~1-2 hours (mostly DNS propagation wait).
