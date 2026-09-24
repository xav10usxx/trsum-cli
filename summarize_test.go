package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestSummarizeRoutePercentiles(t *testing.T) {
	input := `
{"route":"/api/orders","latency_ms":10}
{"route":"/api/orders","latency_ms":20}
{"route":"/api/orders","latency_ms":30}
{"route":"/api/orders","latency_ms":40}
{"route":"/api/users","latency_ms":5}
{"route":"/api/users","latency_ms":15}
`

	got, err := Summarize(strings.NewReader(input), "route")
	if err != nil {
		t.Fatalf("Summarize returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d summaries, want 2", len(got))
	}

	orders := got[0]
	if orders.Route != "/api/orders" || orders.Count != 4 {
		t.Fatalf("unexpected orders summary: %+v", orders)
	}
	assertClose(t, orders.P50, 25)
	assertClose(t, orders.P90, 37)
	assertClose(t, orders.P99, 39.7)
	assertClose(t, orders.Max, 40)

	users := got[1]
	if users.Route != "/api/users" || users.Count != 2 {
		t.Fatalf("unexpected users summary: %+v", users)
	}
	assertClose(t, users.P50, 10)
	assertClose(t, users.P90, 14)
	assertClose(t, users.P99, 14.9)
	assertClose(t, users.Max, 15)
}

func TestSummarizeSkipsBlankLines(t *testing.T) {
	input := `
{"route":"/health","latency_ms":2}

`
	got, err := Summarize(strings.NewReader(input), "route")
	if err != nil {
		t.Fatalf("Summarize returned error: %v", err)
	}
	if len(got) != 1 || got[0].Route != "/health" || got[0].Count != 1 {
		t.Fatalf("unexpected summaries: %+v", got)
	}
}

func TestSummarizeRejectsMalformedLine(t *testing.T) {
	input := `{"route":"/health","latency_ms":2}
not json
`
	_, err := Summarize(strings.NewReader(input), "route")
	if err == nil {
		t.Fatal("expected error for malformed line")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error does not identify line: %v", err)
	}
}

func TestSummarizeRejectsNegativeLatency(t *testing.T) {
	input := `{"route":"/health","latency_ms":-1}`
	_, err := Summarize(strings.NewReader(input), "route")
	if err == nil {
		t.Fatal("expected error for negative latency")
	}
}

func TestWriteCSV(t *testing.T) {
	summaries := []Summary{{
		Route: "/health",
		Count: 2,
		P50:   1,
		P90:   2,
		P99:   3,
		Max:   4,
	}}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, summaries); err != nil {
		t.Fatalf("WriteCSV returned error: %v", err)
	}
	want := `route,count,p50_ms,p90_ms,p99_ms,max_ms
/health,2,1.00,2.00,3.00,4.00
`
	if buf.String() != want {
		t.Fatalf("WriteCSV output = %q, want %q", buf.String(), want)
	}
}

func TestParseArgsAllowsFlagAfterPath(t *testing.T) {
	cfg, err := parseArgs([]string{"traces.jsonl", "--group", "route"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.path != "traces.jsonl" || cfg.groupBy != "route" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseArgsRejectsUnknownGroup(t *testing.T) {
	_, err := parseArgs([]string{"traces.jsonl", "--group", "host"})
	if err == nil {
		t.Fatal("expected error for unknown group")
	}
}

func assertClose(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.001 {
		t.Fatalf("got %v, want %v", got, want)
	}
}
