package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBackoff005SourceContract(t *testing.T) {
    source, err := os.ReadFile("exponential.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if randomizationFactor == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if randomizationFactor != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
