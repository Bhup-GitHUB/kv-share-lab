package main

import (
	"fmt"
	"strconv"
	"text/tabwriter"
)

const bytesPerMiB = 1 << 20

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

func ttft(table *tabwriter.Writer, s shape, models []preset, prompt, output int, msPerPass float64) {
	fmt.Fprintf(table, "%d prompt tokens, %d output tokens, %s ms per layer pass\n\n", prompt, output, decimal(msPerPass))
	fmt.Fprintln(table, "Preset\tPrefill (ms)\tDecode (ms)\tTTFT (ms)")
	decode := decodePasses(s, output) * msPerPass
	for _, p := range models {
		prefill := prefillPasses(s, p, prompt) * msPerPass
		fmt.Fprintf(table, "%s\t%.2f\t%.2f\t%.2f\n", p.name, prefill, decode, ttftMS(s, p, prompt, msPerPass))
	}
}

func compare(table *tabwriter.Writer, s shape, models []preset, memGB float64, prompt int, msPerPass float64) {
	fmt.Fprintf(table, "%s GB KV budget, %d prompt tokens, %s ms per layer pass\n\n", decimal(memGB), prompt, decimal(msPerPass))
	fmt.Fprintln(table, "Preset\tKV per 1k (MiB)\tMax context (tokens)\tPrefill work\tTTFT (ms)")
	for _, p := range models {
		memory := kvBytes(s, p, 1000) / bytesPerMiB
		context := maxContext(s, p, memGB*bytesPerGB)
		fmt.Fprintf(table, "%s\t%.4f\t%.0f\t%.2f%%\t%.2f\n", p.name, memory, context, 100*p.own, ttftMS(s, p, prompt, msPerPass))
	}
}
