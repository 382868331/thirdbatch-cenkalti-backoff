package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBackoff002SourceContract(t *testing.T) {
    source, err := os.ReadFile("retry.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if args.MaxElapsedTime > 0 && time.Since(startedAt)+next > args.MaxElapsedTime {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if args.MaxElapsedTime > 0 || time.Since(startedAt)+next > args.MaxElapsedTime {") {
        t.Fatalf("mutated source contract is still present")
    }
}
