package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBackoff006SourceContract(t *testing.T) {
    source, err := os.ReadFile("error.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if e.err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if e.err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
