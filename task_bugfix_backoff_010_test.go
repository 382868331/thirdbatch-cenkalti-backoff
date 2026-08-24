package backoff

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBackoff010SourceContract(t *testing.T) {
    source, err := os.ReadFile("timer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "func (t *defaultTimer) C() <-chan time.Time {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func (t *defaultTimer) C() <=-chan time.Time {") {
        t.Fatalf("mutated source contract is still present")
    }
}
