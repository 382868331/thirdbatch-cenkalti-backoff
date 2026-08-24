package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBackoff004SourceContract(t *testing.T) {
    source, err := os.ReadFile("timer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t.timer == nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
