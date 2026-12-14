package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/dotheng/supply-graph/internal/api"
	"github.com/dotheng/supply-graph/internal/dataset"
	"github.com/dotheng/supply-graph/internal/simulation"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "validate":
		fs := flag.NewFlagSet("validate", flag.ExitOnError)
		dir := fs.String("dataset", "datasets/lithium-battery", "dataset directory")
		scenario := fs.String("scenario", "", "scenario JSON (defaults to first scenario only when supplied explicitly)")
		_ = fs.Parse(os.Args[2:])
		if *scenario == "" {
			fmt.Fprintln(os.Stderr, "provide --scenario path so both network and scenario are validated")
			os.Exit(2)
		}
		input, err := dataset.Load(*dir, *scenario)
		fatalIf(err)
		graph, err := dataset.Validate(input)
		fatalIf(err)
		fmt.Printf("valid: %d nodes, %d edges, %d nodes in dependency order\n", len(graph.Nodes), len(graph.Edges), len(graph.Order))

	case "simulate":
		fs := flag.NewFlagSet("simulate", flag.ExitOnError)
		dir := fs.String("dataset", "datasets/lithium-battery", "dataset directory")
		scenario := fs.String("scenario", "datasets/lithium-battery/scenarios/chile-port-closure.json", "scenario JSON")
		_ = fs.Parse(os.Args[2:])
		input, err := dataset.Load(*dir, *scenario)
		fatalIf(err)
		graph, err := dataset.Validate(input)
		fatalIf(err)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		fatalIf(enc.Encode(simulation.Run(graph, input.Scenario)))

	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		addr := fs.String("addr", ":8080", "HTTP listen address")
		_ = fs.Parse(os.Args[2:])
		fmt.Printf("API listening on %s\n", *addr)
		fatalIf(http.ListenAndServe(*addr, api.New()))

	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: supply-graph <validate|simulate|serve> [flags]")
	fmt.Fprintln(os.Stderr, "  validate --dataset DIR --scenario FILE")
	fmt.Fprintln(os.Stderr, "  simulate --dataset DIR --scenario FILE")
	fmt.Fprintln(os.Stderr, "  serve --addr :8080")
}

func fatalIf(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
