package main

import (
	"encoding/csv"
	"io"
	"strconv"
)

func WriteCSV(w io.Writer, summaries []Summary) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"route", "count", "p50_ms", "p90_ms", "p99_ms", "max_ms"}); err != nil {
		return err
	}
	for _, summary := range summaries {
		record := []string{
			summary.Route,
			strconv.Itoa(summary.Count),
			formatMS(summary.P50),
			formatMS(summary.P90),
			formatMS(summary.P99),
			formatMS(summary.Max),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func formatMS(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
