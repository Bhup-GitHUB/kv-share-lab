package main

import (
	"fmt"
	"strconv"
	"text/tabwriter"
)

func decimal(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func size(table *tabwriter.Writer, s shape, models []preset, context int) {
	fmt.Fprintf(table, "KV cache for %d context tokens\n\n", context)
	fmt.Fprintln(table, "Preset\tBytes/token\tTotal bytes\tLess vs normal")
	baseline := kvPerToken(s, presets[0])
	for _, p := range models {
		perToken := kvPerToken(s, p)
		reduction := 100 * (1 - perToken/baseline)
		fmt.Fprintf(table, "%s\t%s\t%s\t%.2f%%\n", p.name, decimal(perToken), decimal(kvBytes(s, p, context)), reduction)
	}
}

func budget(table *tabwriter.Writer, s shape, models []preset, memGB float64) {
	fmt.Fprintf(table, "KV cache budget of %s GB\n\n", decimal(memGB))
	fmt.Fprintln(table, "Preset\tMax context (tokens)")
	for _, p := range models {
		fmt.Fprintf(table, "%s\t%.0f\n", p.name, maxContext(s, p, memGB*bytesPerGB))
	}
}
