package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisHuh020SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_select.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(options) <= 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(options) < 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
