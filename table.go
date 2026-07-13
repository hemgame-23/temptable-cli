package main

import (
	"fmt"
	"io"
	"strconv"
)

const (
	columnHeader = "%10s %12s\n"
	rowFormat    = "%10s %12s\n"
	maxRows      = 10000
	tolerance    = 1e-9
)

func printTable(w io.Writer, opts options) error {
	if opts.step <= 0 {
		return fmt.Errorf("step must be greater than zero")
	}
	if opts.to < opts.from {
		return fmt.Errorf("to must be greater than or equal to from")
	}

	fmt.Fprintf(w, columnHeader, "Celsius", "Fahrenheit")
	rows := 0
	for c := opts.from; c <= opts.to+tolerance; c += opts.step {
		if rows >= maxRows {
			return fmt.Errorf("table exceeds %d rows", maxRows)
		}
		f := CelsiusToFahrenheit(c)
		fmt.Fprintf(w, rowFormat, formatTemperature(c), formatTemperature(f))
		rows++
	}
	return nil
}

func formatTemperature(value float64) string {
	return strconv.FormatFloat(value, 'f', 1, 64)
}
