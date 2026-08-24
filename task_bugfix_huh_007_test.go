package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh007SourceContract(t *testing.T) {
    source, err := os.ReadFile("field_filepicker.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "adjust++ // picker's own help height") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "adjust-- // picker's own help height") {
        t.Fatalf("mutated source contract is still present")
    }
}
