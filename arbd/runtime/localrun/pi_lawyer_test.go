package localrun

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const runningLawyerStatus = `{"status":"waiting","phase":"arguments","case_status":"open","current_opportunity":null}`

func piStatusServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lawyerapi/v1/status" || r.URL.Query().Get("case_id") != "case-1" || r.URL.Query().Get("role_id") != "defendant" {
			t.Errorf("status request = %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write status: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func piAssistantEnd(stopReason string, errorMessage string) string {
	return fmt.Sprintf(`{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":%q,"errorMessage":%q}}`, stopReason, errorMessage)
}

// fakeRuntimeRuns returns the first line of each command in the fake
// container runtime log.  Instructions span several lines.
func fakeRuntimeRuns(t *testing.T) []string {
	t.Helper()
	var runs []string
	for _, line := range strings.Split(readFakeRuntimeLog(t), "\n") {
		if strings.HasPrefix(line, "run --rm ") {
			runs = append(runs, line)
		}
	}
	return runs
}

func receiveAgentErr(t *testing.T, state *runState) error {
	t.Helper()
	select {
	case err := <-state.agentErrs:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("no agent error")
		return nil
	}
}

func TestPiLawyerContinuesAfterModelStop(t *testing.T) {
	state := newPiLawyerTestState(t, lawyerAuthConfig{Mode: "api-key"})
	state.caseBase = piStatusServer(t, runningLawyerStatus).URL
	t.Setenv("FAKE_CONTAINER_RUNTIME_STDOUT", piAssistantEnd("stop", ""))
	if err := state.startPiLawyer(context.Background(), "defendant", "19780"); err != nil {
		t.Fatalf("start Pi lawyer: %v", err)
	}
	err := receiveAgentErr(t, state)
	want := fmt.Sprintf("podman process pi-lawyer-defendant-continue-%d exited before case completion after %d continuations", maxPiLawyerContinuations, maxPiLawyerContinuations)
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v", err)
	}
	runs := fakeRuntimeRuns(t)
	if len(runs) != maxPiLawyerContinuations+1 {
		t.Fatalf("runs = %d:\n%s", len(runs), strings.Join(runs, "\n"))
	}
	if strings.Contains(runs[0], "--continue") || strings.Contains(runs[0], piLawyerContinueMessage) {
		t.Fatalf("first run continues a session: %s", runs[0])
	}
	for i, run := range runs[1:] {
		for _, want := range []string{
			fmt.Sprintf("--name aard-case-1-defendant-continue-%d ", i+1),
			"--continue -e " + defaultPiMCPAdapter + " --mode json -p " + piLawyerContinueMessage,
			"-v " + filepath.Join(state.opts.OutputDir, "pi-lawyer-defendant") + ":" + piContainerHome,
		} {
			if !strings.Contains(run, want) {
				t.Fatalf("run %d missing %q: %s", i+1, want, run)
			}
		}
		log := filepath.Join(state.logDir, fmt.Sprintf("pi-lawyer-defendant-continue-%d.stdout", i+1))
		if _, err := os.Stat(log); err != nil {
			t.Fatalf("continuation log: %v", err)
		}
	}
}

func TestPiLawyerExitFailsAfterErrorStop(t *testing.T) {
	state := newPiLawyerTestState(t, lawyerAuthConfig{Mode: "api-key"})
	state.caseBase = piStatusServer(t, runningLawyerStatus).URL
	t.Setenv("FAKE_CONTAINER_RUNTIME_STDOUT", piAssistantEnd("error", "upstream returned 500"))
	if err := state.startPiLawyer(context.Background(), "defendant", "19780"); err != nil {
		t.Fatalf("start Pi lawyer: %v", err)
	}
	err := receiveAgentErr(t, state)
	want := `podman process pi-lawyer-defendant exited before case completion: the last model response stopped with reason "error": upstream returned 500`
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v", err)
	}
	if runs := fakeRuntimeRuns(t); len(runs) != 1 {
		t.Fatalf("runs = %d", len(runs))
	}
}

func TestPiLawyerExitAfterCaseFinished(t *testing.T) {
	for _, body := range []string{
		`{"status":"done","phase":"closed","case_status":"closed"}`,
		`{"status":"waiting","phase":"deliberation","case_status":"open"}`,
	} {
		state := newPiLawyerTestState(t, lawyerAuthConfig{Mode: "api-key"})
		state.caseBase = piStatusServer(t, body).URL
		proc := &processRecord{name: "pi-lawyer-defendant", piOutput: newPiTailLogWriter(io.Discard)}
		launch := &piLawyerLaunch{role: "defendant"}
		if err := state.handlePiLawyerExit(context.Background(), proc, launch); err != nil {
			t.Fatalf("status %s: %v", body, err)
		}
		if len(state.processes) != 0 || launch.continuations != 0 {
			t.Fatalf("status %s: processes %d continuations %d", body, len(state.processes), launch.continuations)
		}
	}
}

func TestPiTailLogWriterRecordsLastAssistantStop(t *testing.T) {
	writer := newPiTailLogWriter(io.Discard)
	if got := writer.lastAssistantStop().describe(); got != "Pi printed no assistant message" {
		t.Fatalf("empty stop = %q", got)
	}
	lines := []string{
		piAssistantEnd("toolUse", ""),
		`{"type":"message_end","message":{"role":"toolResult","stopReason":"other"}}`,
		"not JSON",
		piAssistantEnd("stop", ""),
		`{"type":"turn_end","message":{"role":"assistant","stopReason":"length"}}`,
	}
	if _, err := writer.Write([]byte(strings.Join(lines, "\n") + "\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := writer.lastAssistantStop(); got != (piAssistantStop{reason: "stop"}) {
		t.Fatalf("stop = %#v", got)
	}
}
