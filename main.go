package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type config struct {
	path    string
	groupBy string
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "trsum:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	cfg, err := parseArgs(args)
	if err != nil {
		return err
	}
	file, err := os.Open(cfg.path)
	if err != nil {
		return fmt.Errorf("open %s: %w", cfg.path, err)
	}
	defer file.Close()

	summaries, err := Summarize(file, cfg.groupBy)
	if err != nil {
		return err
	}
	return WriteCSV(stdout, summaries)
}

func parseArgs(args []string) (config, error) {
	cfg := config{groupBy: "route"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--group":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("--group needs a value")
			}
			cfg.groupBy = args[i+1]
			i++
		case strings.HasPrefix(arg, "--group="):
			cfg.groupBy = strings.TrimPrefix(arg, "--group=")
		case arg == "-h" || arg == "--help":
			return cfg, fmt.Errorf("usage: trsum traces.jsonl --group route")
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			if cfg.path != "" {
				return cfg, fmt.Errorf("multiple input files")
			}
			cfg.path = arg
		}
	}
	if cfg.path == "" {
		return cfg, fmt.Errorf("usage: trsum traces.jsonl --group route")
	}
	if cfg.groupBy != "route" {
		return cfg, fmt.Errorf("unsupported group %q", cfg.groupBy)
	}
	return cfg, nil
}
