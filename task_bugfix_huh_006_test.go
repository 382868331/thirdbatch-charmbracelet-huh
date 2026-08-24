package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh006SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_text.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t.id == msg.id && t.title.bindingsHash == msg.hash {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if t.id != msg.id && t.title.bindingsHash == msg.hash {") {
        t.Fatalf("mutated source contract is still present")
    }
}
