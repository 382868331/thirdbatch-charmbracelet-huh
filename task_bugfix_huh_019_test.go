package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh019SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_input.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i.description.val != \"\" || i.description.fn != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i.description.val != \"\" && i.description.fn != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
