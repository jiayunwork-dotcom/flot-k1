package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"flot-k1/internal/iofmt"
	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
	"flot-k1/internal/server"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "flot-k1: "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing subcommand; use 'flot-k1 recover <case.json>'")
	}
	switch args[0] {
	case "recover":
		return runRecover(args[1:])
	case "-http", "--http":
		return runHTTP(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q; only 'recover' is supported", args[0])
	}
}

func runRecover(args []string) error {
	fs := flag.NewFlagSet("recover", flag.ContinueOnError)
	verbose := fs.Bool("v", false, "show per-stage breakdown")
	unit := fs.String("unit", "min", "label for the time unit in output")
	asJSON := fs.Bool("json", false, "emit the report as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) != 1 {
		return fmt.Errorf("recover expects exactly one case file argument")
	}
	path := rest[0]

	doc, err := iofmt.LoadFile(path)
	if err != nil {
		return err
	}
	if issues := doc.Validate(); len(issues) > 0 {
		return fmt.Errorf("%s", iofmt.FormatIssues(issues))
	}

	if len(doc.Tanks) == 1 {
		params, perr := doc.ToParams()
		if perr != nil {
			return perr
		}
		rep, rerr := kinetics.BuildReport(params)
		if rerr != nil {
			return rerr
		}
		if *asJSON {
			return iofmt.PrintSingleJSON(doc.Tanks[0].Name, rep.Recovery, rep.Residual, rep.NearEnd)
		}
		out := iofmt.RenderParams(doc.Tanks[0].Name, rep.Recovery, rep.Residual, rep.NearEnd,
			iofmt.RenderOptions{Verbose: *verbose, Unit: *unit})
		fmt.Print(out)
		return nil
	}

	chain, cerr := doc.ToChain()
	if cerr != nil {
		return cerr
	}
	rep, rerr := series.Evaluate(chain)
	if rerr != nil {
		return rerr
	}
	if *asJSON {
		return iofmt.PrintJSONReport(chain.Name, rep)
	}
	out := iofmt.Render(rep, iofmt.RenderOptions{Verbose: *verbose, Unit: *unit})
	fmt.Print(out)
	return nil
}

func runHTTP(args []string) error {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	if len(args) > 1 {
		return fmt.Errorf("-http accepts at most one listen address")
	}
	fmt.Printf("flot-k1 HTTP on http://localhost%s\n", addr)
	return http.ListenAndServe(addr, server.New("web", "example/cu-rougher.json"))
}

func printHelp() {
	fmt.Print(`flot-k1 - first-order flotation recovery accounting

Usage:
  flot-k1 recover <case.json>   evaluate recovery from a case file
  flot-k1 help                  show this message

The case file is a JSON document with a "tanks" array. Each tank has:
  name      string   label for the tank (optional)
  rmax      number   maximum recovery in (0, 1]
  k         number   first-order rate constant, must be > 0
  time      number   flotation time, must be >= 0
  feed_grade number  mass fraction of metal in feed (optional)

With a single tank the first-order model R = Rmax*(1 - e^{-k t}) is used.
With multiple tanks the tailings of each tank feed the next, combined in series.
`)
}
