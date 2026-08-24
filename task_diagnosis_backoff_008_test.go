package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBackoff008SourceContract(t *testing.T) {
    source, err := os.ReadFile("error.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "func (e *permanent) Is(target error) bool { return target == ErrPermanent }") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func (e *permanent) Is(target error) bool { return target != ErrPermanent }") {
        t.Fatalf("mutated source contract is still present")
    }
}
