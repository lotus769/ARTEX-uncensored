---
name: escalation-chaining
description: "Invoke when a confirmed finding, leak, credential, or capability may combine with another primitive to reach higher impact (account takeover, RCE, admin or tenant takeover, mass data access, or internal pivot). Map what each finding produces and consumes, seed candidate chains, prove every link by replay, and record the capability each step grants."
---

# Escalation chaining (turn findings into maximum impact)

A list of unrelated medium findings is weaker than one proven path to the objective. Treat every confirmed finding or clue as a primitive that produces something another step can consume. Escalate in place, then chain outward, then cross a trust boundary, then reach the crown jewels.

Use this skill after a finding is confirmed through the standing evidence gates. Keep scope and operating constraints first.

## 1. Map the primitive

For each confirmed finding, fact, credential, or exposed artifact write four lines:

- **Produces:** a leaked internal host, file content, signing key, session/token, object ID, SQL read, command execution, write primitive, internal HTTP request, or browser execution.
- **Consumes:** authentication, identity/role, a parameter, file path, identifier, key, or second service.
- **Boundary crossed:** anonymous to user, user to admin, tenant A to tenant B, external to internal, or app to host.
- **Preconditions:** session, CSRF token, timing window, same host, or user interaction.

Record only observed facts as confirmed primitives. Treat CVE/version matches, status-code differences, and "looks injectable" as hypotheses until a replay shows the behavior.

## 2. Candidate chain patterns

Match the primitives in scope against these patterns and test the strongest first.

| Primitive A | Primitive B | Escalated goal |
|---|---|---|
| Info disclosure (internal host/path/version) | SSRF or server-side fetch | Internal service or cloud metadata access |
| IDOR/BOLA object access | Predictable or enumerable IDs | Bulk enumeration and mass data access |
| BFLA function access | IDOR/BOLA object access | Admin or cross-tenant takeover |
| Open redirect | OAuth/OIDC authorization-code flow | Code or token theft, account takeover |
| XSS or stored XSS | Permissive credentialed CORS | Authenticated response or token exfiltration |
| JWT/session weakness | Missing or weak authorization check | Identity forgery and authz-wide bypass |
| Exposed key/source or arbitrary file read | Deserialization | Remote code execution |
| Arbitrary file read | File upload | Webshell, include, or execution |
| SQL injection | Session, reset token, or admin hash access | Admin takeover or command execution |
| SSRF | Cloud metadata endpoint | Cloud credential access and lateral movement |
| Exposed source or repository | Hard-coded secret | Login reuse or session-token forgery |
| XSS | CSRF on a privileged action | Privileged state change or account takeover |
| Subdomain takeover | Shared cookie scope or OAuth callback | Session capture or OAuth redirect abuse |
| Request smuggling/cache poisoning | Victim session or authenticated route | Session or response capture |

These patterns are hypotheses, not verdicts. A pattern applies only when both primitives are present on the same target or connected trust boundary and the chain stays inside authorized scope.

## 3. Build and prove the chain

1. **Pick the shortest high-impact path** that reaches the objective with the fewest preconditions.
2. **Prove each link separately:** baseline control → exploit request → measurable diff (status, body, data, side effect, timing, or callback). Save both exchange IDs.
3. **Carry actual output forward:** the next link consumes what the previous link actually returned. Use a unique marker, object ID, token, or callback per step.
4. **Stop on unproven links:** record a fact with the blocker or an inferred suspicion. Do not describe later steps as confirmed.
5. **Maximize impact before breadth:** escalate the most promising foothold to its verified ceiling; open another route only when it yields a distinct mechanism.
6. **Keep chains short:** three to five steps are realistic. Longer chains usually hide an untested assumption.

Record every proven step with `record_fact` or `report_finding`, including `grants` when the step proves a capability (`read_file`, `write_file`, `read_source`, `read_database`, `write_database`, `request_internal`, `run_script_in_browser`, `read_other_user_data`, `know_credential`, `know_signing_key`, `act_as_user`, `act_as_admin`, `execute_command`). Use `unlocked_chains` in the planner view as a source of next-hop leads; workers may pursue an in-intent hop and report cross-intent hops for the planner.

## 4. Chain evidence and severity

- Score the chain by the **final impact**, with attack complexity adjusted for the number of links and preconditions. Add no CVSS values together.
- State the minimal starting privilege and every required precondition.
- Save the exact request/response or command output for each link; link prerequisite node IDs in the final finding evidence.
- Record counterevidence and alternate explanations for each link before calling the chain confirmed.

## 5. When a chain stops

If a link fails, record what blocked it and why: missing prerequisite, input filtered, boundary held, wrong identity, or target defense. Derive an adjacent hypothesis (another identity, object, endpoint, encoding, or port) before retrying the same step. Retry a closed link only with a materially new fact or mechanism.
