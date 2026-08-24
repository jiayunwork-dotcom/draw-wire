// Command draw-wire computes the drawing stress of round wire pulled through a
// die, using the Sachs upper-bound model with logarithmic strain.
//
// Usage:
//
//	draw-wire stress <case.json>
//
// The "stress" subcommand loads a JSON case, validates it, computes the drawing
// stress, the load ratio sigma_d/sigma_y, and the break verdict for every pass.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"draw-wire/internal/geom"
	"draw-wire/internal/input"
	"draw-wire/internal/report"
	"draw-wire/internal/sachs"
	"draw-wire/internal/safety"
)

const safetyMargin = 0.2

func main() {
	if len(os.Args) < 2 {
		fail(errors.New("missing subcommand; use 'stress <case.json>'"))
	}
	switch os.Args[1] {
	case "stress":
		runStress(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "usage: draw-wire stress <case.json>")
		os.Exit(0)
	default:
		fail(fmt.Errorf("unknown subcommand %q", os.Args[1]))
	}
}

func runStress(args []string) {
	fs := flag.NewFlagSet("stress", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "emit a machine-readable JSON report")
	fs.Parse(args)
	if fs.NArg() < 1 {
		fail(errors.New("stress requires a case file path"))
	}
	path := fs.Arg(0)

	spec, err := input.FromFile(path)
	if err != nil {
		fail(fmt.Errorf("load case: %w", err))
	}
	if err := spec.Validate(); err != nil {
		fail(fmt.Errorf("invalid case: %w", err))
	}

	sched, err := input.NewSchedule(spec)
	if err != nil {
		fail(fmt.Errorf("schedule: %w", err))
	}

	fr := spec.FrictionOf()
	tbl := report.Table{Material: spec.Material}
	for i, p := range spec.Passes {
		geo := geom.Geometry{EntryDiameter: p.EntryDiameter, ExitDiameter: p.ExitDiameter}
		eps, eerr := geo.LogStrain()
		if eerr != nil {
			fail(fmt.Errorf("pass %d strain: %w", i+1, eerr))
		}
		sigmaD, serr := sachs.Stress(spec.FlowStress, geo, fr)
		if serr != nil {
			fail(fmt.Errorf("pass %d stress: %w", i+1, serr))
		}
		v, aerr := safety.Assess(sigmaD, spec.FlowStress, safetyMargin)
		if aerr != nil {
			fail(fmt.Errorf("pass %d assess: %w", i+1, aerr))
		}
		fac, _ := safety.Factor(sigmaD, spec.FlowStress)
		rat, _ := safety.Ratio(sigmaD, spec.FlowStress)
		tbl.Lines = append(tbl.Lines, report.Line{
			Pass:    i + 1,
			Strain:  eps,
			SigmaD:  sigmaD,
			Ratio:   rat,
			Verdict: v,
			Factor:  fac,
		})
	}
	_ = sched

	if *asJSON {
		out, jerr := tbl.ToJSON()
		if jerr != nil {
			fail(fmt.Errorf("render json: %w", jerr))
		}
		fmt.Println(string(out))
		return
	}
	fmt.Print(tbl.RenderText())
	fmt.Printf("verdict: %s\n", tbl.Summary())
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "draw-wire: "+err.Error())
	os.Exit(1)
}
