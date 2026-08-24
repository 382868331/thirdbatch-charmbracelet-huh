package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh001SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_multiselect.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if msg.id == m.id && msg.hash == m.title.bindingsHash {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if msg.id == m.id || msg.hash == m.title.bindingsHash {") {
        t.Fatalf("mutated source contract is still present")
    }
}
