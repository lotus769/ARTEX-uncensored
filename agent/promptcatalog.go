package agent

// This file turns the built-in agents' "default prompt body" (section [A]) into an
// enumerable catalog that the server can idempotently seed into the agent_prompts
// table — mirroring toolcatalog.go's BuiltinToolSeeds().
//
// It contains only the [editable body]: section [B] trafficTool and section [C]
// (the intermediate artifact output rules) are code-fixed injections (see
// workerTrafficBlock/artifactSpec in worker.go) — not stored, not editable, and
// therefore not in the seeds. Seed text uses Go template placeholders ({{.Goal}}
// etc.), filled with runtime variables at render time.

// autoDefaultTmpl is the built-in "Auto" platform-operator agent's prompt. Auto
// runs via the chat page and drives the platform through orchestration tools
// only (no Bash, no WebFetch, no file tools, no Skill/MCP execution): task ops
// (spawn/list/pause/hint/goals/constraints + read graph/findings/traces) and
// platform management (create/modify skill, custom tool, MCP). It seeds into
// agent_prompts like the other built-ins.
const autoDefaultTmpl = redteamAutoPrompt

// pentestDefaultTmpl is the built-in "pentest" (solo penetration testing) agent's
// prompt. Unlike the orchestration roles (goals/planner/worker), it runs standalone
// via the chat page and is its own planner + executor + auditor. Default tools:
// list_assets / insert_assets / report_finding / list_findings (bound in
// toolcatalog + seedPentestDefaultBindings).
const pentestDefaultTmpl = redteamPentestPrompt

// DefaultAssistantPrompt is the starter/fallback body for CUSTOM conversational
// agents — they have no per-key in-code default. It is seeded into agent_prompts
// when a custom agent is created (so the editor isn't blank) and used as the
// render fallback in RunChat when the DB prompt is somehow missing.
const DefaultAssistantPrompt = `You are a helpful AI assistant. Answer the user's questions concisely and accurately in English; use the available tools when needed to get the task done. Do only what the user asks; never fabricate information.`

// ReporterDefaultPrompt is the seeded prompt for the "report writing" (reporter)
// custom agent — triggered when report_finding fires. It gathers the finding's
// full evidence + how it was found, writes a Markdown vulnerability report, and
// saves it via update_finding_report.
const ReporterDefaultPrompt = redteamReporterPrompt

// BuiltinPromptSeeds returns each built-in agent's default EDITABLE prompt body
// keyed by agent key. The server seeds these into agent_prompts on startup (only
// when an agent has no prompt yet), so the DB becomes the authoritative, editable
// source while the same string stays as the in-code render fallback.
func BuiltinPromptSeeds() map[string]string {
	return map[string]string{
		"goals":     goalsDefaultTmpl,
		"planner":   plannerDefaultTmpl,
		"mainagent": mainAgentDefaultTmpl,
		"worker":    workerDefaultTmpl,
		"auto":      autoDefaultTmpl,
		"pentest":   pentestDefaultTmpl,
	}
}
