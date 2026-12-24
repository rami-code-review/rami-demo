package main

import (
	"strings"
	"testing"
)

func TestGenerateCodeLengthAndAlphabet(t *testing.T) {
	code, err := generateCode(defaultCodeLength)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != defaultCodeLength {
		t.Fatalf("got length %d, want %d", len(code), defaultCodeLength)
	}
	for _, r := range code {
		if !strings.ContainsRune(codeAlphabet, r) {
			t.Fatalf("unexpected character %q in generated code", r)
		}
	}
}
