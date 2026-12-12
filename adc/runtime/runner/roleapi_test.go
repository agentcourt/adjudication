package runner

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"adjudication/adc/runtime/spec"
)

func TestObserverCannotActOnActiveTurn(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)

	status := api.statusResponseLocked(roleAPIRequest{CaseID: "case-1", RoleID: "observer"})
	if status["status"] != "active" {
		t.Fatalf("observer status = %#v, want active read access", status)
	}

	response, statusCode := api.doLocked(roleAPIRequest{
		CaseID:        "case-1",
		RoleID:        "observer",
		OpportunityID: "opp-1",
		Tool:          "send_work_notes",
		Arguments:     map[string]any{"notes": "observer should not be able to write notes for plaintiff"},
	})
	if statusCode != http.StatusConflict {
		t.Fatalf("observer do status = %d, response = %#v", statusCode, response)
	}
	if response["ok"] != false {
		t.Fatalf("observer do response = %#v", response)
	}
	if turn.completed {
		t.Fatalf("observer do completed the active turn")
	}

	response, statusCode = api.doLocked(roleAPIRequest{
		CaseID:        "case-1",
		RoleID:        "observer",
		OpportunityID: "opp-1",
		Tool:          "submit_decision",
		Arguments:     map[string]any{"kind": "pass", "reason": "observer should not be able to pass for plaintiff"},
	})
	if statusCode != http.StatusConflict {
		t.Fatalf("observer submit status = %d, response = %#v", statusCode, response)
	}
	if response["ok"] != false {
		t.Fatalf("observer submit response = %#v", response)
	}
	if turn.completed {
		t.Fatalf("observer submit completed the active turn")
	}
}

func TestObserverCannotReportFailureForActiveTurn(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)

	response, statusCode := api.failLocked(roleAPIRequest{
		CaseID:  "case-1",
		RoleID:  "observer",
		Message: "observer should not be able to fail plaintiff",
	})
	if statusCode != http.StatusConflict {
		t.Fatalf("observer fail status = %d, response = %#v", statusCode, response)
	}
	if response["ok"] != false {
		t.Fatalf("observer fail response = %#v", response)
	}
	if turn.completed {
		t.Fatalf("observer fail completed the active turn")
	}
	select {
	case result := <-turn.done:
		t.Fatalf("observer fail sent turn result: %#v", result)
	default:
	}
}

func TestWorkNotesStayOutOfTurnTranscript(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)

	response, statusCode := api.doLocked(roleAPIRequest{
		CaseID:        "case-1",
		RoleID:        "plaintiff",
		OpportunityID: "opp-1-t1",
		Tool:          "send_work_notes",
		Arguments:     map[string]any{"notes": "plan, work log, and evidence analysis"},
	})
	if statusCode != http.StatusOK {
		t.Fatalf("send notes status = %d, response = %#v", statusCode, response)
	}
	if response["ok"] != true {
		t.Fatalf("send notes response = %#v", response)
	}
	if len(turn.transcript) != 0 {
		t.Fatalf("transcript = %#v, want no work-note entry", turn.transcript)
	}
	raw, err := os.ReadFile(api.r.workNotesPath())
	if err != nil {
		t.Fatalf("read work notes: %v", err)
	}
	if !strings.Contains(string(raw), "plan, work log, and evidence analysis") {
		t.Fatalf("work notes = %s", string(raw))
	}
	if turn.completed {
		t.Fatalf("send_work_notes completed the active turn")
	}
}

func TestJurorRoleAPISpecsIncludeRecordReaders(t *testing.T) {
	r := &Runner{}
	specs := r.roleAPIToolSpecs(spec.RoleSpec{Name: "juror"}, leanOpportunity{})
	names := map[string]bool{}
	for _, toolSpec := range specs {
		names[strings.TrimSpace(stringOrDefault(toolSpec["name"], ""))] = true
	}
	for _, name := range []string{"get_case", "list_case_files", "read_case_text_file", "request_case_file", "read_case_file_bytes"} {
		if !names[name] {
			t.Fatalf("juror tool specs missing %s: %#v", name, specs)
		}
	}
}

func TestRoleAPIPromptIncludesDeadlineAndBudgets(t *testing.T) {
	r := &Runner{
		state: map[string]any{
			"case": map[string]any{"status": "active"},
		},
	}
	deadline := time.Date(2026, 6, 6, 10, 30, 0, 0, time.UTC)
	prompt, err := r.buildRoleAPIPrompt(
		spec.RoleSpec{Name: "plaintiff"},
		map[string]any{"role": "plaintiff", "state": map[string]any{"phase": "trial"}},
		leanOpportunity{
			OpportunityID: "opp-1",
			Objective:     "Submit a technical report.",
			AllowedTools:  []string{"submit_technical_report"},
			MayPass:       true,
		},
		deadline,
		30*time.Minute,
		3,
		30,
	)
	if err != nil {
		t.Fatalf("build prompt: %v", err)
	}
	for _, want := range []string{
		`Current view:` + "\n" + `{"role":"plaintiff","state":{"phase":"trial"}}`,
		"Deadline: submit this turn before 2026-06-06 10:30:00 UTC.",
		"The remaining_time_ms field in each response is live.",
		"Decision attempts: 3.",
		"Support tool calls: 30 per turn.",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q\n%s", want, prompt)
		}
	}
}

func TestCurrentTurnPayloadIncludesDeadlineAt(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	turn.deadline = time.Date(2026, 6, 6, 10, 30, 0, 0, time.UTC)

	payload := api.currentTurnPayloadLocked(turn)
	if payload["deadline_at"] != "2026-06-06T10:30:00Z" {
		t.Fatalf("deadline_at = %#v", payload["deadline_at"])
	}
	if toInt(payload["remaining_time_ms"]) < 0 {
		t.Fatalf("remaining_time_ms = %#v", payload["remaining_time_ms"])
	}
}

func TestRoleAPIDoRejectsExpiredTurn(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	turn.deadline = time.Now().Add(-time.Second)
	turn.timeout = time.Second

	response, statusCode := api.doLocked(roleAPIRequest{
		CaseID:        "case-1",
		RoleID:        "plaintiff",
		OpportunityID: "opp-1",
		Tool:          "send_work_notes",
		Arguments:     map[string]any{"notes": "late notes"},
	})
	if statusCode != http.StatusConflict {
		t.Fatalf("expired do status = %d, response = %#v", statusCode, response)
	}
	if response["status"] != "expired" || response["ok"] != false {
		t.Fatalf("expired do response = %#v", response)
	}
	if !turn.completed {
		t.Fatalf("expired do did not complete the turn")
	}
	if len(turn.transcript) != 0 {
		t.Fatalf("transcript = %#v, want no late tool execution", turn.transcript)
	}
	select {
	case result := <-turn.done:
		if result.err == nil || !strings.Contains(result.err.Error(), "plaintiff opportunity timed out after 1s") {
			t.Fatalf("turn result error = %v", result.err)
		}
	default:
		t.Fatalf("expired do did not publish turn result")
	}
}

func TestRoleAPIStatusExpiresPastDeadline(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	turn.deadline = time.Now().Add(-time.Second)
	turn.timeout = time.Second

	response := api.statusResponseLocked(roleAPIRequest{CaseID: "case-1", RoleID: "plaintiff"})
	if response["status"] != "waiting" {
		t.Fatalf("expired status response = %#v", response)
	}
	if !turn.completed {
		t.Fatalf("expired status did not complete the turn")
	}
	select {
	case result := <-turn.done:
		if result.err == nil || !strings.Contains(result.err.Error(), "plaintiff opportunity timed out after 1s") {
			t.Fatalf("turn result error = %v", result.err)
		}
	default:
		t.Fatalf("expired status did not publish turn result")
	}
}

func TestSubmitDecisionWithoutPayloadNamesMissingFields(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	turn.opportunity.AllowedTools = []string{"answer_voir_dire_question"}
	turn.opportunity.Constraints = map[string]any{"payload_defaults": map[string]any{"juror_id": "J2"}}

	_, rejection := api.submitDecisionLocked(turn, map[string]any{"kind": "tool", "tool_name": "answer_voir_dire_question"})
	errObj, _ := rejection["error"].(map[string]any)
	want := "The submit_decision call for answer_voir_dire_question had no payload object.  Put exchange_id, response in payload."
	if errObj["message"] != want {
		t.Fatalf("rejection = %#v", rejection)
	}
	if turn.attemptsRemaining != 2 {
		t.Fatalf("attempts remaining = %d, want 2", turn.attemptsRemaining)
	}
}

func TestRequiredFieldsForToolReadsActionSchema(t *testing.T) {
	got := strings.Join(requiredFieldsForTool("answer_voir_dire_question"), ",")
	if got != "exchange_id,juror_id,response" {
		t.Fatalf("required fields = %q", got)
	}
}

func testRoleAPIWithActiveTurn(t *testing.T) (*roleAPIServer, *externalOpportunityTurn) {
	t.Helper()

	r := &Runner{
		cfg: Config{CaseID: "case-1", ScenarioBaseDir: t.TempDir()},
		state: map[string]any{
			"case": map[string]any{"status": "active", "phase": "trial"},
		},
	}
	api := newRoleAPIServer(r)
	r.roleAPI = api
	turn := &externalOpportunityTurn{
		turnIndex: 1,
		role:      spec.RoleSpec{Name: "plaintiff"},
		opportunity: leanOpportunity{
			OpportunityID: "opp-1",
			Phase:         "trial",
			Kind:          "plaintiff_opening",
			MayPass:       true,
		},
		deadline:          time.Now().Add(time.Minute),
		attemptsMax:       3,
		attemptsRemaining: 3,
		supportBudget:     30,
		view:              map[string]any{"role": "plaintiff"},
		done:              make(chan externalOpportunityResult, 1),
	}
	api.active = turn
	return api, turn
}

func TestSupportToolsReturnOpportunitySummary(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	turn.prompt = "full prompt"
	for _, tool := range []string{"send_work_notes", "case_status", "no_such_tool"} {
		response, _ := api.doLocked(roleAPIRequest{
			CaseID:        "case-1",
			RoleID:        "plaintiff",
			OpportunityID: "opp-1-t1",
			Tool:          tool,
			Arguments:     map[string]any{"notes": "notes"},
		})
		opportunity, _ := response["opportunity"].(map[string]any)
		if opportunity["opportunity_id"] != "opp-1-t1" || opportunity["full_opportunity"] != fullOpportunityHint {
			t.Fatalf("%s opportunity = %#v", tool, opportunity)
		}
		for _, key := range []string{"prompt", "view", "available_tool_specs"} {
			if _, ok := opportunity[key]; ok {
				t.Fatalf("%s opportunity has %s: %#v", tool, key, opportunity)
			}
		}
	}
	status := api.statusResponseLocked(roleAPIRequest{CaseID: "case-1", RoleID: "plaintiff"})
	full, _ := status["opportunity"].(map[string]any)
	if full["prompt"] != "full prompt" || full["available_tool_specs"] == nil {
		t.Fatalf("full opportunity = %#v", full)
	}
}

func TestAgentOpportunityIDIsUniquePerTurn(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	next := *turn
	next.turnIndex = 2
	if turn.agentOpportunityID() == next.agentOpportunityID() {
		t.Fatalf("turns 1 and 2 share agent opportunity id %q", turn.agentOpportunityID())
	}
	if got := api.currentTurnPayloadLocked(turn)["opportunity_id"]; got != "opp-1-t1" {
		t.Fatalf("payload opportunity_id = %#v", got)
	}
	response, statusCode := api.doLocked(roleAPIRequest{
		CaseID:        "case-1",
		RoleID:        "plaintiff",
		OpportunityID: "opp-1",
		Tool:          "send_work_notes",
		Arguments:     map[string]any{"notes": "notes"},
	})
	if statusCode != http.StatusConflict {
		t.Fatalf("engine opportunity id status = %d, response = %#v", statusCode, response)
	}
}

func TestOpportunityViewOnlyForJuror(t *testing.T) {
	api, turn := testRoleAPIWithActiveTurn(t)
	if _, ok := api.opportunityPayloadLocked(turn)["view"]; ok {
		t.Fatalf("plaintiff opportunity has view")
	}
	turn.role = spec.RoleSpec{Name: "juror"}
	if api.opportunityPayloadLocked(turn)["view"] == nil {
		t.Fatalf("juror opportunity has no view")
	}
}

func TestWithoutStateRemovesOnlyState(t *testing.T) {
	resp := map[string]any{"ok": true, "result_kind": "pass_recorded", "action": nil, "state": map[string]any{"case": map[string]any{}}}
	got := withoutState(resp)
	if _, ok := got["state"]; ok || len(got) != 3 || got["result_kind"] != "pass_recorded" {
		t.Fatalf("withoutState = %#v", got)
	}
	if _, ok := resp["state"]; !ok {
		t.Fatalf("withoutState changed its argument")
	}
}
