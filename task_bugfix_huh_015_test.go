package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh015SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_note.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if escape || codeblock {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if escape && codeblock {") {
        t.Fatalf("mutated source contract is still present")
    }
}
