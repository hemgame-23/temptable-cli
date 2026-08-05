package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		name string
		c    float64
		want float64
	}{
		{name: "freezing", c: 0, want: 32},
		{name: "boiling", c: 100, want: 212},
		{name: "body", c: 37, want: 98.6},
		{name: "negative", c: -40, want: -40},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CelsiusToFahrenheit(tc.c)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("CelsiusToFahrenheit(%v) = %v, want %v", tc.c, got, tc.want)
			}
		})
	}
}

func TestParseOptions(t *testing.T) {
	var stderr bytes.Buffer
	opts, err := parseOptions([]string{"--from", "-10", "--to", "10", "--step", "5"}, &stderr)
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if opts.from != -10 || opts.to != 10 || opts.step != 5 {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestParseOptionsRejectsZeroStep(t *testing.T) {
	var stderr bytes.Buffer
	_, err := parseOptions([]string{"--step", "0"}, &stderr)
	if err == nil {
		t.Fatal("expected zero step to be rejected")
	}
}

func TestPrintTable(t *testing.T) {
	var buf bytes.Buffer
	if err := printTable(&buf, options{from: 0, to: 20, step: 10}); err != nil {
		t.Fatalf("printTable returned error: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"Celsius", "Fahrenheit", "0.0", "32.0", "10.0", "50.0", "20.0", "68.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestPrintTableRejectsInvertedRange(t *testing.T) {
	var buf bytes.Buffer
	err := printTable(&buf, options{from: 10, to: 0, step: 1})
	if err == nil {
		t.Fatal("expected inverted range to be rejected")
	}
}

func TestFormatTemperature(t *testing.T) {
	cases := []struct {
		value float64
		want  string
	}{
		{32, "32.0"},
		{-40, "-40.0"},
		{98.6, "98.6"},
	}
	for _, tc := range cases {
		if got := formatTemperature(tc.value); got != tc.want {
			t.Errorf("formatTemperature(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestPrintTableSingleRow(t *testing.T) {
	var buf bytes.Buffer
	if err := printTable(&buf, options{from: 5, to: 5, step: 1}); err != nil {
		t.Fatalf("printTable returned error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "5.0") || !strings.Contains(out, "41.0") {
		t.Fatalf("unexpected single-row output:\n%s", out)
	}
}
