package spinner

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh011SourceContract(t *testing.T) {
    source, err := os.ReadFile("spinner.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s.ctx == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && s.ctx == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
