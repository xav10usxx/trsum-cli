package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

type Trace struct {
	Route     string  `json:"route"`
	Status    int     `json:"status"`
	LatencyMS float64 `json:"latency_ms"`
	Timestamp string  `json:"timestamp"`
}

type Summary struct {
	Route string
	Count int
	P50   float64
	P90   float64
	P99   float64
	Max   float64
}

func Summarize(r io.Reader, groupBy string) ([]Summary, error) {
	if groupBy == "" {
		groupBy = "route"
	}
	if groupBy != "route" {
		return nil, fmt.Errorf("unsupported group %q", groupBy)
	}

	groups := make(map[string][]float64)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var trace Trace
		if err := json.Unmarshal([]byte(line), &trace); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if trace.Route == "" {
			return nil, fmt.Errorf("line %d: missing route", lineNo)
		}
		if trace.LatencyMS < 0 {
			return nil, fmt.Errorf("line %d: negative latency", lineNo)
		}
		groups[trace.Route] = append(groups[trace.Route], trace.LatencyMS)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read traces: %w", err)
	}

	routes := make([]string, 0, len(groups))
	for route := range groups {
		routes = append(routes, route)
	}
	sort.Strings(routes)

	summaries := make([]Summary, 0, len(routes))
	for _, route := range routes {
		values := groups[route]
		sort.Float64s(values)
		summaries = append(summaries, Summary{
			Route: route,
			Count: len(values),
			P50:   percentile(values, 50),
			P90:   percentile(values, 90),
			P99:   percentile(values, 99),
			Max:   values[len(values)-1],
		})
	}
	return summaries, nil
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	rank := (p / 100) * float64(len(sorted)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))
	if lower == upper {
		return sorted[lower]
	}
	weight := rank - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}
