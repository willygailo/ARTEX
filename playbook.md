# AUTHORIZED LAB TEST PLAYBOOK v2.0 (Development & Multi-TLD Lab)

> **Classification:** Authorized Internal Development & Lab Testing Only  
> **Companion Config:** [`playbook.yml`](./playbook.yml) (`apiVersion: artex.lab/v2`)  
> **Platform:** ARTEX Autonomous Security Assessment Stack (`http://localhost:8787`)  
> **Default LLM:** `NVIDIA — Nemotron 3 Ultra 550B` (`nvidia/nemotron-3-ultra-550b-a55b`)

---

## 1. Scope Policy & Multi-TLD Support

This playbook supports **any TLD and network format** for your **explicitly authorized development and lab targets**:

- **Global & Country-Code TLDs:** `.com`, `.ph`, `.com.ph`, `.org.ph`, `.edu.ph`, `.net`, `.org`, `.io`, `.dev`, `.app`, `.local`, `.internal`, and any other valid TLD.
- **ARTEX Native `task_scope` Kinds:** Directly maps to ARTEX PostgreSQL `task_scope.kind`:
  - `root_domain` — e.g., `test.com`, `lab.example.ph`, `staging.company.com.ph` (supports authorized in-scope subdomain discovery when `include_subdomains: true`)
  - `subdomain` — e.g., `api.lab.example.com.ph` (including custom ports like `:8443` or `:3000`)
  - `ip` — e.g., `192.168.1.50`
  - `cidr` — e.g., `172.30.0.0/24`
- **Explicit Binding Rule:** Every engagement must explicitly declare its authorized target(s) in `targets[]` inside [`playbook.yml`](./playbook.yml) (never unscoped global internet wildcards like `*`, `*.com`, or `*.ph`).
- **Platform Safety Preserved:** ARTEX's built-in destructive-command `intercept_rules` (blocking `rm -rf`, `DROP DATABASE`, `TRUNCATE`, `FLUSHALL`, etc.) remain active, and DoS/unbounded flooding or logging unredacted secrets remain prohibited.

---

## 2. Execution Profiles

Select the profile via `active_profile` in [`playbook.yml`](./playbook.yml) (or specify it directly in your ARTEX chat prompt):

| Profile | Default? | Mid-Run Pauses | State-Changing Lab Checks | Rate Limit (RPS / Concurrency) | Best For |
|---|---|---|---|---|---|
| **`autonomous_lab`** | **Yes** | None (`false`) | Allowed inside bound lab scope | `20 RPS` / `10 concurrent` | Full end-to-end continuous testing on owned dev/lab targets (`ARTEX_AUTONOMOUS_LAB_MODE=true`) |
| **`guided_lab`** | No | Pause before Phase 3 & writes | Approval required | `5 RPS` / `3 concurrent` | Shared staging environments or step-by-step review |
| **`fast_smoke`** | No | None (`false`) | Read-only (Phase 0–1 only) | `10 RPS` / `5 concurrent` | Quick connectivity, TLS/headers, and endpoint discovery sanity check |

---

## 3. ARTEX Agent Pipeline & Built-In Skills

Each phase aligns directly with ARTEX's multi-agent architecture and built-in skills (`skills/`):

| Phase | Phase ID | ARTEX Agents | Built-In Skills | Primary Deliverable |
|---|---|---|---|---|
| **Phase 0** | `phase_0_preflight` | `auto`, `goals`, `planner` | — | Bound `task_scope` + connectivity & TLS baseline |
| **Phase 1** | `phase_1_asset_and_api_recon` | `asset_mapper`, `worker` | `scopesentry`, `api-recon`, `playwright-cli` | Subdomains, SPA routes, API catalog, headers/cookies audit |
| **Phase 2** | `phase_2_architecture_and_auth_review` | `planner`, `worker`, `credential_processor` | `api-recon` | Auth/session map, CORS/CSRF review, verification plan |
| **Phase 3** | `phase_3_comprehensive_lab_verification` | `mainagent`, `worker`, `pentest` | `api-recon`, `playwright-cli` | Verified OWASP Web + API + Logic findings |
| **Phase 4** | `phase_4_cross_role_access_matrix` | `pentest`, `worker`, `credential_processor` | `api-recon` | Cross-role matrix (`anonymous` / `user_a` / `user_b` / `admin`) |
| **Phase 5** | `phase_5_evidence_and_deduplication` | `reporter`, `worker` | — | Deduplicated findings with redacted `:8788` traffic evidence |
| **Phase 6** | `phase_6_reporting_and_retest` | `reporter`, `retester` | `api-recon`, `playwright-cli` | Developer remediation guide + post-fix retest statuses |

---

## 4. Phase-by-Phase Runbook

### Phase 0 — Scope Binding & Reachability Pre-Flight (`phase_0_preflight`)
- Validate every enabled entry in `targets[]` and bind it into ARTEX `task_scope` (`root_domain`, `subdomain`, `ip`, or `cidr`).
- Verify DNS resolution, HTTP/HTTPS connectivity, redirect chains, and TLS certificates from the Docker sandbox (`artex-sandbox:polyglot`).
- **Stop Condition:** Halt immediately if `targets[]` has no enabled entry or all bound targets are unreachable.

### Phase 1 — Asset, Route & API Attack Surface Discovery (`phase_1_asset_and_api_recon`)
- Discover in-scope subdomains when `include_subdomains: true` on a bound `root_domain` (via `scopesentry` / DNS checks).
- Fingerprint web servers, frameworks, reverse proxies, and API gateways.
- Audit security headers (`HSTS`, `CSP`, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`) and cookie flags (`Secure`, `HttpOnly`, `SameSite`).
- Map public metadata (`robots.txt`, `sitemap.xml`, `/.well-known/*`, OpenAPI/Swagger, GraphQL schemas) using `api-recon`.
- Crawl client-rendered SPA routes and capture XHR/fetch traffic through `playwright-cli` and the ARTEX recording proxy (`:8788`).

### Phase 2 — Architecture, Authentication & Configuration Audit (`phase_2_architecture_and_auth_review`)
- Document authentication flows (cookies, JWT, OAuth/OIDC, API keys, refresh tokens) and session expiration/rotation behavior.
- Audit CORS headers (`Access-Control-Allow-Origin`, `Access-Control-Allow-Credentials`) and CSRF protections.
- Check for verbose stack traces, debug endpoints, exposed source maps, and dev/staging configuration leaks.
- Register authorized test accounts (`anonymous`, `user_a`, `user_b`, `admin`) via `credential_processor` using env/credential references (no plaintext secrets in files).

### Phase 3 — Comprehensive OWASP Web & API Verification (`phase_3_comprehensive_lab_verification`)
Run systematic, non-destructive verification mapped to **OWASP Top 10 (Web)**, **OWASP API Security Top 10**, and **OWASP ASVS**:
1. **Broken Access Control (`A01 / API1 / API3 / API5`):** Route guards, object/property authorization, mass assignment, admin isolation.
2. **Cryptographic & Transport Hygiene (`A02`):** HTTPS enforcement, token signing/expiry validation, cache control, secret hygiene in URLs/bundles.
3. **Input Validation & Output Encoding (`A03`):** Server-side schema validation, parameterized queries, context-aware output encoding, safe parser configs using benign verification canaries.
4. **Insecure Design & Business Logic (`A04 / API6`):** Workflow state-transition guards, idempotency, quota/quantity/price invariants.
5. **Security Misconfiguration (`A05 / API8`):** Headers, CORS, verbose errors, HTTP method controls, exposed dev/admin routes or storage buckets.
6. **Authentication & Session Hygiene (`A07 / API2`):** Session rotation, logout invalidation, reset token hygiene, JWT `alg`/`iss`/`aud` enforcement, CSRF checks.
7. **SSRF, File Upload & Path Handling (`A10 / API7`):** URL allowlisting on server-side fetchers, upload MIME/extension/size checks, canonical path enforcement.
8. **Rate Limiting & Resource Bounds (`API4`):** Pagination caps, query complexity bounds, and throttling headers (without DoS load flooding).

### Phase 4 — Multi-Role Authorization & Tenant Isolation Matrix (`phase_4_cross_role_access_matrix`)
- Replay authenticated endpoints as `anonymous` to confirm authentication enforcement.
- Replay `user_a` object references using `user_b` credentials to catch horizontal IDOR / BOLA.
- Replay privileged/admin endpoints as `user_a` to catch vertical BFLA.
- Inspect responses for over-exposed privileged fields (BOPLA).

### Phase 5 — Evidence Verification, Redaction & Deduplication (`phase_5_evidence_and_deduplication`)
- Link every confirmed finding to reproducible HTTP evidence captured via ARTEX traffic proxy (`:8788`).
- Redact `Authorization`, `Cookie`, `Set-Cookie`, `X-API-Key`, `X-Auth-Token`, passwords, JWTs, and secrets.
- Filter out false positives and merge duplicate root causes.

### Phase 6 — Developer Remediation Report & Retest Loop (`phase_6_reporting_and_retest`)
- Produce an executive summary and per-finding developer remediation guide (exact code/config fix, severity, OWASP/CWE mapping, and safe local reproduction steps).
- After patching, run `retester` on remediated endpoints and mark each item `Fixed`, `Partially Fixed`, or `Still Vulnerable`.

---

## 5. Ready-to-Use ARTEX Chat Prompts

Replace the example target URL(s) below with your actual authorized lab domain (`.com`, `.ph`, `.com.ph`, `.local`, IP, or CIDR):

### A. Full Autonomous Lab Run (Any TLD — `.com`, `.ph`, `.com.ph`, IP/CIDR)
```text
Create and run an authorized development lab security assessment following playbook.md and playbook.yml using the `autonomous_lab` profile.

Authorized Target(s):
- https://test.com (scope_kind: root_domain, include_subdomains: true)

Instructions:
- Bind the target(s) strictly into task_scope and execute Phases 0 through 6 continuously without mid-run approval pauses.
- Use built-in skills (scopesentry, api-recon, playwright-cli) for full web, SPA, and API coverage.
- Respect ARTEX built-in destructive-command intercept rules, keep verification non-destructive, redact all secrets in evidence, and produce a developer remediation report.
```

### B. Multi-Target Lab Run (`.com` + `.ph` + Local IP Example)
```text
Create an authorized lab assessment task following playbook.yml (`autonomous_lab` profile) with multiple bound targets:
1. https://app.my-lab.com (root_domain, include_subdomains: true)
2. https://api.my-lab.ph (subdomain, include_subdomains: false)
3. http://192.168.1.50:3000 (ip)

Bind all three into task_scope, run Phases 0–6 end-to-end, map cross-role access control where credentials are provided, and summarize verified findings with redacted traffic evidence and code fixes.
```

### C. Deep API & SPA Audit (`api-recon` + `playwright-cli`)
```text
Run an authorized API and SPA security audit following playbook.yml (`autonomous_lab` profile) for: https://api.my-lab.com.ph

Focus on Phases 1–5 using api-recon and playwright-cli: enumerate all REST/GraphQL/XHR endpoints, audit auth/JWT/CORS/CSRF, test OWASP API Top 10 controls and cross-role authorization, and deliver redacted HTTP evidence plus remediation steps.
```

### D. Post-Fix Retest (`retester`)
```text
Run Phase 6 (Retest) from playbook.yml against https://test.com to verify our patched findings only. Capture redacted HTTP evidence via traffic proxy (:8788) and mark each finding as Fixed, Partially Fixed, or Still Vulnerable.
```
