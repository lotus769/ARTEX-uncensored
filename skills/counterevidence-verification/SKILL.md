---
name: counterevidence-verification
description: "Invoke before reporting or triaging any finding: enforce the baseline, exploit, and measurable-difference gates, build the strongest counterevidence case, calibrate severity to demonstrated impact, and record proof-of-exploitation evidence without inflating confidence."
---

# Counterevidence and verification (prove it before reporting it)

Every finding is a claim that needs a discriminating test. A version match, a 200 response, a WAF block, a stack trace, a reflected value, or one slow response is a lead. It becomes a finding only after a real trigger produces a measurable difference that a benign control does not produce.

## 1. Three gates before `report_finding`

1. **Baseline:** send the benign or unmodified request and record status, length, key body fields, timing, and identity.
2. **Exploit:** send one controlled attack payload or action and record the same fields.
3. **Diff:** compare baseline and exploit. State the measurable difference in one sentence.

A valid difference is one of:

- Access control: the exploit reaches data or an action the baseline identity cannot.
- Injection: the exploit produces a server-side error, data extraction, consistent timing delta, or OOB callback that the control does not.
- Business logic: the exploit changes server-side state or violates an invariant.
- SSRF: the exploit reaches an internal host, metadata endpoint, or callback the baseline does not.
- Authentication/session: the exploit yields a valid session, token, or privileged action the control cannot.

If baseline and exploit both return 200 with equivalent bodies and no state change, the candidate is a lead, not a finding. Timing differences need repeated samples, a control, and separation beyond jitter. Blind/OOB proof requires a correlated callback or log hit plus the origin exchange.

## 2. Counterevidence gate

Before filing, argue the strongest case against the finding along five axes:

- **Reachability:** can a real attacker reach this input from outside the tested path?
- **Preconditions:** does exploitation require an unrealistic starting position, same-origin admin, or a feature flag?
- **Downstream controls:** does a proxy, WAF, authorization check, or sandbox block the impact after the trigger?
- **Scope:** is the asset and destination inside authorized scope?
- **Simpler explanation:** is this a framework default, cached error, static error, or expected behavior?

Write the result in `counterevidence`: what you tested that failed, what control you ran, and what would change your conclusion. Write `confidence_rationale` when confidence is below high. Confidence stays `observed` only for directly seen behavior; inferred mechanisms are recorded as inferred facts.

## 3. Severity calibration

Calibrate to demonstrated impact, not to the vulnerability class alone:

| Severity | Anchor |
|---|---|
| Critical | Unauthenticated RCE, full database dump, authentication bypass to admin, tenant-wide takeover |
| High | Authenticated RCE, stored XSS with session takeover, bulk PII disclosure, SQLi with confirmed extraction |
| Medium | Reflected XSS with interaction, CSRF on state change, internal path/version/configuration leak, limited access-control bypass |
| Low | Missing hardening headers with a proven exploit path, verbose error without sensitive data, self-XSS |

Apply these guardrails:

- Execution-dependent classes (XSS, SSTI, command injection, deserialization) without execution evidence stay medium or unverified candidates, even when the reflection or parser behavior is confirmed.
- One slow response is not blind injection. A WAF block is not proof of vulnerability or safety.
- A version/CVE match is a lead to test against a live reachable sink.
- Inflate no score to match a chain; score the demonstrated end state and document the simpler primitive separately.

## 4. ARTEX evidence contract

- `record_fact` records exploration, including negative and blocked work. Quote verbatim output in `evidence`, declare `source`, and keep `confidence` honest.
- `report_finding` records a confirmed vulnerability only after a real trigger in this run. Attach real `traffic_refs` in reproduction order with roles `baseline`, `proof`, `verification`, or `supporting` when the traffic is available. Bind verified traffic through the reporter or by `traffic_refs`; never invent traffic IDs.
- `update_finding_report` declares `poe_level` (0-4) and `evidence_quotes` copied verbatim from a bound proof or verification response body. The server checks each quote; unverifiable quotes keep the finding unverified.
- `traffic_blind_diff` compares already-captured exchanges for boolean, timing, and reflection oracles; it sends no requests. Use it for blind or reflection confirmation.
- `diff_identity` compares two recorded identities for access-control differences. Matching 200 responses alone prove nothing; compare the returned data and state.

## 5. Retest discipline

When retesting a finding, run the original essential trigger again and an equivalent negative control. A reproduced verdict needs the control showing the anomaly is specific to the vulnerability. A fixed verdict needs the trigger to fail while a normal control still works. A blocked or missing environment remains inconclusive; state what was missing and what was checked.
