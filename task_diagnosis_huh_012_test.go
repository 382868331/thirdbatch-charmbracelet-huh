package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisHuh012SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_select.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s.filtering && (msg.String() == \"k\" || msg.String() == \"h\") {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if s.filtering && (msg.String() != \"k\" || msg.String() == \"h\") {") {
        t.Fatalf("mutated source contract is still present")
    }
}
