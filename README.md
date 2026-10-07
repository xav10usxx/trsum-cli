# trsum-cli

Summarize JSONL request traces into per-route latency percentiles. Each input line needs `route` and `latency_ms`; output is CSV on stdout.

```sh
go run . traces.jsonl --group route
```

Example output:

```csv
route,count,p50_ms,p90_ms,p99_ms,max_ms
/api/orders,4,25.00,37.00,39.70,40.00
```

Build with `go build -o trsum .`. Run tests with `go test ./...`.
