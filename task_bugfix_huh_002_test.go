package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh002SourceContract(t *testing.T) {
    source, err := os.ReadFile("group.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return true") {
        t.Fatalf("expected source contract is missing")
    }
}
