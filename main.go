package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	defaultFrom = 0.0
	defaultTo   = 100.0
	defaultStep = 10.0
)

type options struct {
	from float64
	to   float64
	step float64
}

func parseOptions(args []string, stderr io.Writer) (options, error) {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(stderr)

	from := fs.Float64("from", defaultFrom, "start Celsius value")
	to := fs.Float64("to", defaultTo, "end Celsius value")
	step := fs.Float64("step", defaultStep, "Celsius increment")

	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	opts := options{from: *from, to: *to, step: *step}
	if opts.step <= 0 {
		return options{}, errors.New("step must be greater than zero")
	}
	if opts.to < opts.from {
		return options{}, errors.New("to must be greater than or equal to from")
	}
	return opts, nil
}

func main() {
	opts, err := parseOptions(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "temptable:", err)
		os.Exit(2)
	}

	if err := printTable(os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "temptable:", err)
		os.Exit(1)
	}
}
