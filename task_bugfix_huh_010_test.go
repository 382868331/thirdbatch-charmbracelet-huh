package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh010SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_text.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t.textarea.CharLimit > 0 && len(input) > t.textarea.CharLimit {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if t.textarea.CharLimit > 0 || len(input) > t.textarea.CharLimit {") {
        t.Fatalf("mutated source contract is still present")
    }
}
