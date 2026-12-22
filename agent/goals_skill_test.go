package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
	actool "github.com/Autumn-27/norma/tool"
)

// TestDecomposeGoalsExposesVisibleSkills verifies the goal decomposer receives
// the Skill meta-tool and the visible-skill index, like every other agent.
func TestDecomposeGoalsExposesVisibleSkills(t *testing.T) {
	old := ToolAugment()
	t.Cleanup(func() { SetToolAugment(old) })
	SetToolAugment(func(_ context.Context, agentKey string) ([]actool.CoreTool, DeferredInfo, func()) {
		if agentKey != "goals" {
			return nil, DeferredInfo{}, func() {}
		}
		return []actool.CoreTool{dummyTool("Skill")},
			DeferredInfo{SkillIndex: SkillIndexBlock([]string{"api-recon"})},
			func() {}
	})

	ts := guardTaskStore(t)
	prov := &scriptedDecomposerProvider{
		turns: [][]llm.StreamEvent{
			toolCallTurn("tc_1", "set_goals", `{"goals":[{"text":"Confirm auth bypass on /admin"}]}`),
			plainTextTurn("Goals submitted."),
		},
	}
	if _, err := DecomposeGoals(t.Context(), prov, t.TempDir(), "Confirm auth bypass on /admin", "", nil, ts, 0, nil); err != nil {
		t.Fatalf("DecomposeGoals: %v", err)
	}
	if len(prov.reqs) == 0 {
		t.Fatal("no provider request captured")
	}
	first := prov.reqs[0]
	hasSkill := false
	for _, tool := range first.Tools {
		if tool.Name == "Skill" {
			hasSkill = true
			break
		}
	}
	if !hasSkill {
		t.Fatalf("goals request missing Skill tool: %+v", first.Tools)
	}
	sys := strings.Join(first.System, "\n\n")
	if !strings.Contains(sys, "Skills available to you") || !strings.Contains(sys, "api-recon") {
		t.Fatalf("goals system prompt missing skill index: %q", sys)
	}
}
