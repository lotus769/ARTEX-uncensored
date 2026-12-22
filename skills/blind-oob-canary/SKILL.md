---
name: blind-oob-canary
description: "Invoke for blind or second-order testing: SSRF, blind command injection or RCE, blind SQLi/template injection, XXE, stored XSS, or any vulnerability whose proof requires an out-of-band callback, timing differential, or reflection marker. Use the operator-configured callback platform and correlate every hit to its origin exchange."
---

# Blind, OOB, and canary testing

Blind vulnerabilities need an oracle that cannot be explained by normal application behavior. Use a unique token per probe, a control request, and a correlated callback or measurable differential. Scope and operating constraints apply to callbacks as well as targets.

## 1. OOB policy

- Use the `dnslog` tool and the operator-configured global callback platform for allocation and polling. Choose no public callback service and fall back to none.
- If the callback tool is unavailable, disabled, or fails, record a blocked fact and continue non-OAST checks; ask the operator to configure or bind DNSLog when needed.
- For scanners, disable automatic OAST registration (for example nuclei `-no-interactsh` and bbot `interactsh_disable=true`). Use only the allocated domain inside the authorized assessment.
- Treat a callback as evidence to correlate, not automatic confirmation: match the token, origin exchange, time window, protocol, and source behavior.

## 2. Unique token discipline

- Mint a unique random token per probe (or per probe family) and embed it in the payload, hostname, path, query, or header.
- Never reuse a token across different payloads or targets; stale callbacks become ambiguous.
- Record the mapping: token -> probe exchange ID -> payload -> target -> expected protocol. Use the token to find the hit and cite the origin exchange ID.
- Hostnames that prepend labels can still correlate when the token sits in a subdomain label; verify the platform normalization rules.

## 3. Blind SQLi, command, template, and XXE

- **Timing:** compare repeated baseline samples and probe samples; require consistent separation beyond jitter. One slow response is not proof. Use a small number of clean samples and a control payload.
- **Boolean blind:** compare true and false payloads to baseline; use `traffic_blind_diff` on recorded exchanges for structure, length, status, and similarity.
- **OOB SQLi/XXE/SSRF/command/template:** inject an allowed callback URL or DNS name; poll for hits; verify the callback is specific to the payload and not a health check.
- **Template injection:** use a unique arithmetic or product canary so the evaluated result cannot collide with normal text.
- **XXE:** try an in-band file read first; use OOB DNS/HTTP when external entities are allowed. Confirm with a benign callback and a minimal file read.
- **Command injection:** prefer time or callback oracles; avoid destructive commands; record the exact command and output.

## 4. Canary and stored reflection

- Inject a unique marker into a field, then check unrelated responses, admin views, exports, logs, and later crawled pages for that marker.
- Classify reflection context (HTML text, attribute, script block, JSON string, header, comment) and whether metacharacters stay unescaped.
- A reflected marker is a lead. Prove execution or state change with a real payload and a control case; stored reflection on another page is stronger evidence than the probe echo on the same page.
- For XSS, verify the browser execution path when the tooling permits; a raw reflection alone is not execution proof.

## 5. Negative control and evidence

- Run the same probe with a harmless or benign value and record both exchanges.
- Keep the origin exchange ID for every probe, along with callback details and any target-side logs or errors.
- Record negative results as facts with `observation_scope`; mark the dimensions not yet tested.
- Clean up listeners, tunnels, uploaded files, and temporary objects when safe and allowed. Stop callbacks and scanners when the proof is complete.
