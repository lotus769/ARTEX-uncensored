---
name: waf-evasion-probing
description: "Invoke when HTTP requests are blocked, reset, timed out, challenged, or rate-limited, or when a route needs parser, framing, HPP, header, or payload-class bypasses. Fingerprint the edge, adapt backoff, preserve budget, use RawHTTP for exact bytes, and fall back to browser tooling for JavaScript checkpoints."
---

# WAF evasion and adaptive probing

Treat defenses as signals about the edge, not as dead ends. Stay inside scope, operation constraints, and the noise profile. Record every defense behavior and every bypass attempt as a fact.

## 1. Order of operations

1. **Map open ports and services first:** a targeted common/top-port scan on the host, then probe the services that respond. When HTTP gives EOF, reset, timeout, or a block, re-check other open ports, virtual hosts, and backends before calling the host down.
2. **Capture one benign baseline:** status, headers, body shape, cookies, server/CDN banner, rate-limit headers, and response time.
3. **Fingerprint the defense:** inspect edge headers, block page markers, challenge scripts, `Retry-After`, and status differences. Recognize common products (Cloudflare, Vercel, AWS WAF/CloudFront, Akamai, F5, DataDome, PerimeterX) from observed artifacts, then test one variable per request.
4. **Classify each response:** normal, application authz failure (401/403 with normal app body), validation error, WAF/rate-limit/lockout/defense (block page, 429, reset, tarpit, challenge), server error, or a measurable differential.
5. **Adapt before spending budget:** after a block, raise delay, honor `Retry-After`, and stop repeating blocked payloads at the same injection point. After three consecutive blocks at one point, skip the remaining payloads there and move to another parameter, route, identity, or port. After five total blocks, back off harder (for example 2 seconds) and reassess.
6. **Do not treat one block as absence:** a 403/406/429 from a WAF is not proof the bug is absent. Attempt each applicable bypass class below, record `class -> probe -> result`, then choose another mechanism.

## 2. Bypass sweep

Apply only classes relevant to the target and permitted by scope/noise constraints.

- **Request shape and parser:** method override and case (`X-HTTP-Method-Override`, `_method`, HEAD/OPTIONS), HTTP version and CL/TE framing, duplicate `Content-Length`, chunked transfer, `Content-Type` switch (JSON/form/multipart/XML/text), charset variants (UTF-7/16, GBK, Shift_JIS, overlong), JSON duplicate keys or nesting, Unicode escapes, parameter duplication/HPP, encoded or null delimiters, path normalization variants (`..;/`, `%2e`, double encoding, backslash, dot/trailing slash, path parameters, `//`), gzip or br encoding.
- **Headers and proxy context:** `X-Forwarded-For`, `X-Real-IP`, `X-Forwarded-Host`, `Host`, `X-Original-URL`, `X-Rewrite-URL`, `X-Requested-With`, `Referer`, `Origin`, realistic browser/client headers, valid session and CSRF tokens, absolute URI form, trailing-dot host, keep-alive or HTTP/2.
- **Normalization and obfuscation:** case, comment, and whitespace alternatives; single, double, or mixed encoding; `%uXXXX`; HTML and numeric entities; Unicode normalization or confusables; keyword splitting; alternate operators and functions; SQL comments and version comments.
- **Per-class payloads:** SQLi comment/version-comment/whitespace splitting and alternate operators; XSS context-specific encoding, entities, event/attribute variants; command separators, variable expansion, and obfuscation; SSRF alternative IP/host representations and allowed redirects; path traversal/LFI encoding, depth, and normalization; template and deserialization syntax variants with a benign callback or file read.
- **Context and allowlist gaps:** static/health/auth paths, allowed file extensions, trusted proxy routes, alternate identities/roles, warm-up sequences, browser-like navigation, pacing, jitter, and `Retry-After`. Test origin/back-end paths only when inside scope.

## 3. ARTEX wire and differential tools

- Use `RawHTTP` for exact bytes, malformed or duplicate headers, unusual line endings, pipelining, or multi-request sequences on one keep-alive connection. Use `RawHTTP` with `waf_differential` (`benign_baseline` plus `blocked_probe`) to compile and compare RFC-conformant variants on one pinned `scheme://host:port`: form charset transcoding, extra `Content-Type` parameters, JSON Unicode escapes, legal chunked splitting, multipart boundary/case variations, and query/body HPP duplication with benign first/last.
- Use `RaceHTTP` for race or TOCTOU checks with a small number of synchronized rounds on a shared session; one burst of 2-5 requests, not a load test.
- Use `WebFetch` or the recording HTTP client for normal probes so traffic is recorded and bindable. Preserve cookies, CSRF tokens, and sessions with the traffic tools when available.
- For JavaScript bot checkpoints (Cloudflare/Vercel/AWS challenge markers), stop raw HTTP retries and use browser tooling when available. Ask the operator for a CAPTCHA/2FA handoff when the environment blocks automated progress; record the blocker.

## 4. HPP and parser behavior

When duplicate parameters are accepted, test parser behavior before exploitation:

- Baseline: `?q=<marker>` and confirm reflection or behavior.
- Append: `?q=1&q=<marker>` and check which value is reflected or validated.
- Prepend: `?q=<marker>&q=1` and check again.
- Conclusion: `first-wins`, `last-wins`, or `both`. Send injection payloads at the position the backend actually processes, and record the observed parser behavior.

## 5. Evidence and stop rules

- Save defense observations as facts: product/header evidence, block status and body shape, rate-limit threshold, lockout behavior, and the class-to-probe result.
- A bypass candidate is a lead until a second orthogonal probe confirms the vulnerable behavior and the measured impact.
- Stop testing a route only after applicable bypass classes were attempted and recorded, or the noise ceiling or budget ends. Then record the blocked fact and pivot to another mechanism, port, virtual host, or backend.
- A platform authorization denial is a scope decision, not a target defense; do not attempt to bypass it with another spelling, IP, alias, or tool.
