package huh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixHuh003SourceContract(t *testing.T) {
    source, err := os.ReadFile("form.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := f.selector.Index() - 1; i >= 0; i-- {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := f.selector.Index() - 1; i >= 0; i++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
