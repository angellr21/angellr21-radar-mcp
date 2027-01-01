# ANGELLR21 Radar — Remote MCP Server for Hyperlocal Market Intelligence

[![Official MCP Registry](https://img.shields.io/badge/Official_MCP_Registry-v3.1.0-11141B?style=flat-square)](https://registry.modelcontextprotocol.io/v0/servers/io.github.angellr21%2Fangellr21-radar/versions/latest)
[![Glama](https://img.shields.io/badge/Glama-Listed_Connector-16A34A?style=flat-square)](https://glama.ai/mcp/connectors/io.github.angellr21/angellr21-radar)
[![mcptry](https://mcptry.com/badge/io.github.angellr21/angellr21-radar)](https://mcptry.com/servers/io.github.angellr21/angellr21-radar)
[![Validate](https://github.com/angellr21/angellr21-radar-mcp/actions/workflows/validate.yml/badge.svg)](https://github.com/angellr21/angellr21-radar-mcp/actions/workflows/validate.yml)
[![Indexed on TensorBlock MCP Index](https://mcp-index.tensorblock.co/v1/servers/github-angellr21-angellr21-radar-mcp-35ef48f7/badge.svg)](https://www.tensorblock.co/mcp/servers/github-angellr21-angellr21-radar-mcp-35ef48f7)


**ANGELLR21 Radar** is a production, multi-tenant **Remote MCP Server** (`Streamable HTTP · 2025-03-26`) and **REST API v1** that equips AI agents (Claude Desktop, Cursor, n8n, Make, and custom orchestrators) with **scientifically rigorous hyperlocal market intelligence** and **closed-loop telemetry**.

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

- **Edge Active–Passive Resilience:** Cloudflare Workers Router + Cloudflare D1 shared state + Private Named Tunnel (`X-Radar-Edge-Auth` origin guard) + Hostinger read-only failover node.
- **Strict Multi-Tenant Isolation (BOLA-Safe):** Per-tenant `a21_live_...` Bearer keys are stored strictly as SHA-256 hashes in Cloudflare D1, locked permanently to `role = "client"` (never admin), and validated in constant time.
- **Anti-Loop Agent Protections:** Mandatory `Idempotency-Key` with atomic composite primary key `(owner_sub, idem_key)` claimed before credit deduction, per-key RPM caps, daily credit limits, monthly 3×3 scientific caps, and persistent FIFO queue backpressure (`429 Retry-After`).
- **SSRF & ToS Compliance:** Dedicated local IP-pinned egress proxy (`SafeDialContext`, ports 80/443 only, no loopback/RFC1918 redirects or DNS rebinding), automated 30-day Places attribute TTL purge via Cloudflare Worker Cron, derived intelligence only (no phone numbers, no raw Google Maps dumps, no AI model training resale).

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

- **Transport:** HTTP Streamable (`2025-03-26`)
- **Endpoint URL:** `https://radar.angellr21.com/mcp`
- **Authentication:** Header Auth → `Authorization: Bearer a21_live_YOUR_API_KEY`

### Go Zero-Dependency Example (`examples/go-mcp-client`)

```bash
export RADAR_API_KEY="a21_live_YOUR_API_KEY"
cd examples/go-mcp-client && go run .
```

The outbound SSRF-safe dialer powering ANGELLR21 Radar's web probes and webhook delivery is also open-sourced as [`angellr21/go-safedial`](https://github.com/angellr21/go-safedial).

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
