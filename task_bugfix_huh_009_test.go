package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh009SourceContract(t *testing.T) {
    source, err := os.ReadFile("form.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if f.selector.Total() == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if f.selector.Total() != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
