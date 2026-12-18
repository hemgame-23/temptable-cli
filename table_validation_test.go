package main

import (
	"bytes"
	"testing"
)

func TestParseOptionsRejectsInvertedRange(t *testing.T) {
	var stderr bytes.Buffer
	_, err := parseOptions([]string{"--from", "10", "--to", "0"}, &stderr)
	if err == nil {
		t.Fatal("expected inverted range to be rejected")
	}
}

func TestPrintTableRejectsZeroStep(t *testing.T) {
	var buf bytes.Buffer
	if err := printTable(&buf, options{from: 0, to: 10, step: 0}); err == nil {
		t.Fatal("expected zero step to be rejected")
	}
}
