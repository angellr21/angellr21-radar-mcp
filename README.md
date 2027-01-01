# ANGELLR21 Radar — Remote MCP Server for Hyperlocal Market Intelligence

[![Official MCP Registry](https://img.shields.io/badge/Official_MCP_Registry-v3.1.0-11141B?style=flat-square)](https://registry.modelcontextprotocol.io/v0/servers/io.github.angellr21%2Fangellr21-radar/versions/latest)
[![Glama](https://img.shields.io/badge/Glama-Listed_Connector-16A34A?style=flat-square)](https://glama.ai/mcp/connectors/io.github.angellr21/angellr21-radar)
[![mcptry](https://mcptry.com/badge/io.github.angellr21/angellr21-radar)](https://mcptry.com/servers/io.github.angellr21/angellr21-radar)
[![Validate](https://github.com/angellr21/angellr21-radar-mcp/actions/workflows/validate.yml/badge.svg)](https://github.com/angellr21/angellr21-radar-mcp/actions/workflows/validate.yml)

**ANGELLR21 Radar** is a production, multi-tenant **Remote MCP Server** (**dual-era Streamable HTTP: `2026-07-28` + `2025-11-25`/`06-18`/`03-26`**) and **REST API v1** (`OpenAPI 3.1`) listed on the [**Official MCP Registry**](https://registry.modelcontextprotocol.io/v0/servers/io.github.angellr21%2Fangellr21-radar/versions/latest), [**Glama**](https://glama.ai/mcp/connectors/io.github.angellr21/angellr21-radar), [**mcptry**](https://mcptry.com/servers/io.github.angellr21/angellr21-radar), [**TensorBlock/awesome-mcp-servers (#14472)**](https://github.com/TensorBlock/awesome-mcp-servers/pull/14472), and [**Sagargupta16/awesome-mcp-servers (#2497)**](https://github.com/Sagargupta16/awesome-mcp-servers/pull/2497). It equips AI agents (Claude Desktop, Cursor, n8n, Make, and custom orchestrators) with **scientifically rigorous hyperlocal market intelligence**, **AI crawler telemetry**, and **closed-loop Zero-PII outcomes**.

### Protocol & Production Hardening Highlights

- **Dual-Era Streamable HTTP & Conformance (`2026-07-28` + `2025-11-25`/`06-18`/`03-26`):** Supports `server/discover`, SEP-2575 `_meta`, SEP-2243 `Mcp-Method`/`Mcp-Name` headers, SEP-2549 `ttlMs`/`cacheScope`, tool `annotations`, typed `outputSchema`/`structuredContent`, and DNS-rebinding origin protection (`@modelcontextprotocol/conformance@0.2.0` verified).
- **Spatial Grids (`3×3` & Optional `hex`) + Shareable SVG Snapshots:** Computes `SoLV`/`ARP`/`ATRP` KPIs across `3×3` square grids or concentric `hex` (`7`/`19`-point) rings, with HMAC-signed shareable SVG snapshots (`/share/grid/{id}.svg`, `noindex`, 1–30 day TTL).
- **Reusable Open-Source Go Modules:** Extracted [`angellr21/go-safedial` (`v0.3.0`)](https://github.com/angellr21/go-safedial) for SSRF-safe pinned IP egress and [`angellr21/go-d1-hmac-bridge` (`v0.1.0`)](https://github.com/angellr21/go-d1-hmac-bridge) for HMAC + per-request nonce Cloudflare D1 persistence.

Instead of fragile HTML scraping or uncalibrated heuristics, ANGELLR21 Radar orchestrates official **Google Cloud** (Places API New, Google Ads 12-month series, GA4 Data API, PageSpeed/CrUX), **Meta Graph API** (Ad Library + 20 km Delivery Estimate), **Cloudflare Radar / GraphQL**, and a native **Go 1.24 HTTP web-gap probe** — returning LLM-optimized derived JSON payloads (`< 4 KB`) with strict tenant isolation and Zero-PII enforcement.

- **Remote MCP Endpoint:** `https://radar.angellr21.com/mcp`
- **Developer Portal & Quickstart:** `https://radar.angellr21.com/docs`
- **OpenAPI 3.1 Specification:** `https://radar.angellr21.com/v1/openapi.json`
- **Public MCP Directory Repository:** `https://github.com/angellr21/angellr21-radar-mcp`
- **Official MCP Registry:** [io.github.angellr21/angellr21-radar](https://registry.modelcontextprotocol.io/v0/servers/io.github.angellr21%2Fangellr21-radar/versions/latest)
- **Glama Connector:** [glama.ai/mcp/connectors/io.github.angellr21/angellr21-radar](https://glama.ai/mcp/connectors/io.github.angellr21/angellr21-radar)
- **mcptry Listing:** [mcptry.com/servers/io.github.angellr21/angellr21-radar](https://mcptry.com/servers/io.github.angellr21/angellr21-radar)
- **Request Beta Access / Console:** `https://radar.angellr21.com`

---

## Architecture & Security Guarantees

- **Edge Active–Passive Resilience:** Cloudflare Workers Router + Cloudflare D1 shared state with `X-Radar-D1-Nonce` replay protection and idempotent-only retries (pattern open-sourced in [`angellr21/go-d1-hmac-bridge v0.1.0`](https://github.com/angellr21/go-d1-hmac-bridge)) + Private Named Tunnel (`X-Radar-Edge-Auth` origin guard) + Hostinger read-only failover node.
- **Strict Multi-Tenant Isolation (BOLA-Safe):** Per-tenant `a21_live_...` Bearer keys are stored strictly as SHA-256 hashes in Cloudflare D1, locked permanently to `role = "client"` (never admin), validated in constant time, and protected by DNS-rebinding origin checks on MCP HTTP requests.
- **Anti-Loop Agent Protections & Standard Webhooks:** Mandatory `Idempotency-Key` with atomic composite primary key `(owner_sub, idem_key)` claimed before credit deduction, per-key RPM caps, daily credit limits, monthly 3×3 scientific caps, persistent FIFO queue backpressure (`429 Retry-After`), and `https://`-only Standard Webhooks (with `X-Radar-*` compatibility and 3 jittered retries).
- **SSRF, Zero-PII & ToS Compliance:** Dedicated local IP-pinned egress proxy ([`angellr21/go-safedial v0.3.0`](https://github.com/angellr21/go-safedial), ports 80/443 only, blocking loopback/RFC1918/`6to4`/`Teredo`/doc/discard ranges, RFC 9110 hop-by-hop stripping, and idle tunnel timeouts), hardened `containsPII` scrubbing on Radar Pulse, AI crawler visibility telemetry (`ClaudeBot`, `PerplexityBot`, `GPTBot`), automated 30-day Places attribute TTL purge via Cloudflare Worker Cron, and derived intelligence only (no phone numbers, no raw Google Maps dumps, no AI model training resale).

---

## Quick Connect (30 Seconds)

### Cursor (`.cursor/mcp.json`)

```json
{
  "mcpServers": {
    "angellr21-radar": {
      "url": "https://radar.angellr21.com/mcp",
      "transport": "streamable-http",
      "headers": {
        "Authorization": "Bearer a21_live_YOUR_API_KEY"
      }
    }
  }
}
```

### Claude Desktop (`claude_desktop_config.json`)

```json
{
  "mcpServers": {
    "angellr21-radar": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "https://radar.angellr21.com/mcp",
        "--header",
        "Authorization: Bearer a21_live_YOUR_API_KEY"
      ]
    }
  }
}
```

### n8n (`MCP Client Tool` Node)

- **Transport:** Dual-era HTTP Streamable (`2026-07-28` + `2025-11-25`/`06-18`/`03-26`, `@modelcontextprotocol/conformance@0.2.0`)
- **Endpoint URL:** `https://radar.angellr21.com/mcp`
- **Authentication:** Header Auth → `Authorization: Bearer a21_live_YOUR_API_KEY`

### Go Zero-Dependency Example (`examples/go-mcp-client`)

```bash
export RADAR_API_KEY="a21_live_YOUR_API_KEY"
cd examples/go-mcp-client && go run .
```

The outbound SSRF-safe dialer powering ANGELLR21 Radar's web probes and webhook delivery is open-sourced as [`angellr21/go-safedial` (`v0.3.0`)](https://github.com/angellr21/go-safedial), and the Cloudflare Worker + D1 HMAC-nonce persistence pattern is published as [`angellr21/go-d1-hmac-bridge` (`v0.1.0`)](https://github.com/angellr21/go-d1-hmac-bridge).

---

## MCP Tools Reference

| Tool | Credits | Required Arguments | Description |
|---|---:|---|---|
| `check_credits` | `0` | `{}` | Returns the isolated account's credit balance, daily/monthly quotas, and per-mode pricing. |
| `run_market_study` | `1` / `5` | `idempotency_key`, `niche`, `city` | Enqueues an asynchronous market study (`quick_niche` = 1 cr, `competitor_audit` = 1 cr, `scientific_market` 3×3 spatial grid = 5 cr) with atomic deduplication and optional HMAC-signed `webhook_url`. |
| `get_study_summary` | `0` | `job_id` | Returns the `< 4 KB` `agent_compact` derived intelligence summary (Opportunity Score, 95% Wilson CI, verified web gap, demand trend, and top highlights) strictly scoped to the caller's `owner_sub`. |
| `list_my_studies` | `0` | `limit` (1–20) | Lists recent compact market studies belonging exclusively to the authenticated client account. |

---

## Example `agent_compact` Output (`< 4 KB`, Zero PII)

```json
{
  "job_id": "rad_f5afda3855c5",
  "status": "completed",
  "mode": "scientific_market",
  "location": "Maracaibo, VE",
  "executive": {
    "opportunity_score": 41,
    "score_band": "Moderate opportunity (36–64)",
    "confidence_level": "Medium",
    "competitors_found": 42,
    "active_ads_found": 11,
    "meta_audience_20km": "429K–505K",
    "web_audit_breakdown": {
      "own_active_website": 15,
      "social_or_aggregator_only": 3,
      "broken_or_unreachable": 4,
      "no_url_in_maps": 20,
      "functional_web_gap_pct": 64.3,
      "wilson_ci95_pct": [49.2, 77.0]
    },
    "sensitivity_monte_carlo_200": { "low": 37, "high": 44, "margin": 4 },
    "highlights": [
      "64.3% of local businesses operate without a working own website (95% Wilson CI: 49.2%–77.0%).",
      "11 verified country-scale Meta ads confirm active paid acquisition in the category."
    ]
  },
  "compliance": "Derived intelligence only (no raw Google Maps data resale or AI training; TTL 30d)."
}
```

---

## Request Access

Private beta keys (`a21_live_...`) are provisioned per agency or developer account at **[https://radar.angellr21.com](https://radar.angellr21.com)**. Full architecture and REST `/v1` examples are published at **[https://radar.angellr21.com/docs](https://radar.angellr21.com/docs)**.
