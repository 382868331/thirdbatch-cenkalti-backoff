package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBackoff009SourceContract(t *testing.T) {
    source, err := os.ReadFile("backoff.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "func (b *ZeroBackOff) NextBackOff() time.Duration { return 0 }") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func (b *ZeroBackOff) NextBackOff() time.Duration { return 1 }") {
        t.Fatalf("mutated source contract is still present")
    }
}
