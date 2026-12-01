package api_test

import (
	"encoding/json"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R32d, R32a: the campaign shows what the model produced and what was
// validated: every recorded call of the campaign, oldest first, with its
// step, attempt, kind, outcome, model, timings, tokens, the validation
// errors of an invalid answer and the raw output (as data, R30).
func TestTheCampaignListsItsLLMCalls(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{Scenario: "invalid_json_once"})
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	r := s.do("GET", "/api/campaigns/"+id+"/llm-calls", "", nil)
	if r.status != 200 {
		t.Fatalf("llm-calls: %d %s", r.status, r.raw)
	}
	var body struct {
		Calls []struct {
			Step, Kind, Outcome, Model string
			Attempt                    int
			LatencyMS                  int64  `json:"latency_ms"`
			InputTokens                *int64 `json:"input_tokens"`
			OutputTokens               *int64 `json:"output_tokens"`
			ValidationErrors           []struct {
				Path, Code string
			} `json:"validation_errors"`
			RawOutput string `json:"raw_output"`
			Prompt    string `json:"prompt_version"`
		}
	}
	if err := json.Unmarshal([]byte(r.raw), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Calls) != 2 {
		t.Fatalf("%d calls: %s", len(body.Calls), r.raw)
	}
	first, repair := body.Calls[0], body.Calls[1]
	if first.Step != "segment" || first.Attempt != 1 || first.Kind != "initial" || first.Outcome != "invalid" ||
		len(first.ValidationErrors) == 0 || first.RawOutput == "" || first.Model == "" || first.Prompt == "" {
		t.Errorf("first call %+v", first)
	}
	if repair.Kind != "repair" || repair.Outcome != "valid" || repair.Attempt != 2 || len(repair.ValidationErrors) != 0 ||
		repair.InputTokens == nil || *repair.InputTokens <= 0 || repair.OutputTokens == nil {
		t.Errorf("repair call %+v", repair)
	}
	if r := s.do("GET", "/api/campaigns/00000000-0000-4000-8000-000000000000/llm-calls", "", nil); r.status != 404 {
		t.Fatalf("unknown campaign: %d", r.status)
	}
}
