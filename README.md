# flot-k1

`flot-k1` is a froth-flotation recovery service. It accounts for the recovery of a
valuable component using the classical first-order rate model, over HTTP
(`-http :8080`, `/api/recover` `/api/bank`) or a CLI subcommand.

Given a maximum attainable recovery `Rmax`, a first-order rate constant `k`,
and a residence (flotation) time `t`, the recovery of a single cell is

    R(t) = Rmax * (1 - exp(-k * t))

The tool also supports stacking several cells in series: the tailings of one
cell become the feed of the next, and the overall recovery is the serial
combination

    R_total = 1 - Product_i (1 - R_i)

A feed grade may be supplied to turn recoveries into a metal mass balance; it
never changes the rate constant `k`.

## What it is for

- Estimate the recovery of a rougher (or any single cell) from its kinetic
  parameters.
- Combine two or more cells in series and read the circuit recovery.
- Check how close an operating point is to its asymptotic maximum recovery.
- Validate a set of kinetic parameters and get a clear error message when they
  are physically impossible.

It is intentionally narrow: it models flotation *recovery kinetics*, not plant
scheduling, concentrate shipping, or adsorption isotherms.

## Usage

Build the binary:

    go build ./...

Recover from a case file:

    flot-k1 recover example/cu-rougher.json

The bundled `example/cu-rougher.json` is a coarse-flotation-scale single cell.
At 2 minutes it recovers just over half of the feed but stays below `Rmax`,
which is what a rougher is expected to do.

Sample output:

    flotation recovery report
    -------------------------
    total recovery : 0.5341
    residual float : 0.4659
    near end        : no

Add `-v` for a per-stage breakdown, `-json` for machine-readable output, and
`-unit` to relabel the time axis (the default unit label is "min"):

    flot-k1 recover -v -json example/cu-rougher.json

For two cells in series, describe both in the `tanks` array; the tool
automatically uses the serial combination:

    flot-k1 recover example/cu-series.json

## Case file format

A case file is a JSON document with a `tanks` array. Each tank has:

| field       | meaning                                            |
|-------------|----------------------------------------------------|
| `name`      | label for the tank (optional)                      |
| `rmax`      | maximum recovery, must be in (0, 1]                |
| `k`         | first-order rate constant, must be > 0             |
| `time`      | flotation time, must be >= 0                       |
| `feed_grade`| mass fraction of metal in the feed (optional)      |

An optional document-level `feed_grade` is used when a tank does not set its
own. The document-level `description` and `name` are free-form metadata.

## Model rules

- At `t = 0` the recovery is exactly 0, for any `Rmax` and `k`.
- As time grows, recovery approaches `Rmax` from below and never exceeds it.
- For the same time, a larger `k` always gives a larger recovery.
- Adding a second cell in series always improves total recovery versus a single
  cell, because it recovers part of the first cell's tailings.
- Interrupting the chain after k completed cells keeps only those k
  contributions; resuming must match the full serial combination.
- An n-mixer bank approaches the batch cell from below and never exceeds it.
- Closing a rougher–cleaner recycle changes circuit recovery versus the first
  open pass; concentrate plus tailings metal equals the feed metal.

If any parameter violates its bounds (`k <= 0`, `t < 0`, or `Rmax` outside
`(0, 1]`), the command prints a diagnostic on stderr and exits with a non-zero
status code.

## Build and test

    go build ./...
    go test ./...
    flot-k1 -http :8080

HTTP: `POST /api/recover` accepts the same case JSON as the CLI; `POST /api/bank` compares an n-cell mixer bank with the batch cell.

The project requires Go 1.21 or later and uses only the standard library.
