package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisHuh004SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_select.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "option := s.options.val[choice-1]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "option := s.options.val[choice+ 1]") {
        t.Fatalf("mutated source contract is still present")
    }
}
