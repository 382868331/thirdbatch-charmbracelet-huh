package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisHuh008SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_filepicker.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if f.title != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if f.title == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
