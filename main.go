// Command brikipedia-mapper runs the stages of the ptwiki graph ingestion
// pipeline: fetch downloads the Wikimedia dumps, build and import ingest
// them into Neo4j.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ravilock/brikipedia-mapper/internal/build"
	"github.com/ravilock/brikipedia-mapper/internal/fetch"
	"github.com/ravilock/brikipedia-mapper/internal/importer"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run dispatches a pipeline stage subcommand and returns the process exit
// code. Progress goes to stdout, diagnostics to stderr.
func run(args []string, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: brikipedia-mapper <fetch|build|import> [flags]")
		return 2
	}
	stage, rest := args[0], args[1:]
	switch stage {
	case "fetch":
		return runFetch(rest, stderr)
	case "build":
		return runBuild(rest, stderr)
	case "import":
		return runImport(rest, stderr)
	default:
		fmt.Fprintf(stderr, "unknown stage %q: expected fetch, build, or import\n", stage)
		return 2
	}
}

func runFetch(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("fetch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	snapshot := fs.String("snapshot", "", "Wikimedia dump snapshot date, e.g. 20261201 (required)")
	dir := fs.String("dir", "dumps", "dump directory to download into")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *snapshot == "" {
		fmt.Fprintln(stderr, "fetch: -snapshot is required (e.g. -snapshot 20261201)")
		return 2
	}
	if err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: *snapshot,
		Dir:      *dir,
		Log:      os.Stdout,
	}); err != nil {
		fmt.Fprintf(stderr, "fetch: %v\n", err)
		return 1
	}
	return 0
}

func runBuild(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "dumps", "directory containing one snapshot of SQL and XML dumps")
	out := fs.String("out", "csv", "output directory for graph CSVs")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "build: unexpected arguments")
		return 2
	}
	if err := build.Run(*dir, *out); err != nil {
		fmt.Fprintf(stderr, "build: %v\n", err)
		return 1
	}
	return 0
}

func runImport(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "csv", "directory containing graph CSV files")
	compose := fs.String("compose", "compose.yaml", "Docker Compose file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "import: unexpected arguments")
		return 2
	}
	if err := importer.Run(*dir, *compose, os.Stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "import: %v\n", err)
		return 1
	}
	return 0
}
