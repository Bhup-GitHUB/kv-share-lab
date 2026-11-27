package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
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

func sweep(table *tabwriter.Writer, s shape, bits, context, prompt int, msPerPass float64) error {
	fmt.Fprintf(table, "%d context tokens, %d prompt tokens, %d bits per KV value, %s ms per layer pass\n\n", context, prompt, bits, decimal(msPerPass))
	fmt.Fprintln(table, "KV ownership\tTotal KV (MiB)\tTTFT (ms)")
	rows := [][]string{{"own_kv_fraction", "kv_bytes_per_token", "kv_bytes", "ttft_ms"}}
	for point := 1000; point >= 500; point -= 25 {
		p := preset{own: float64(point) / 1000, bits: bits}
		memory := kvBytes(s, p, context)
		latency := ttftMS(s, p, prompt, msPerPass)
		fmt.Fprintf(table, "%.3f\t%.2f\t%.2f\n", p.own, memory/bytesPerMiB, latency)
		rows = append(rows, []string{decimal(p.own), decimal(kvPerToken(s, p)), decimal(memory), strconv.FormatFloat(latency, 'g', 12, 64)})
	}

	file, err := os.CreateTemp(".", ".sweep-*.csv")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := csv.NewWriter(file).WriteAll(rows)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), "sweep.csv"); err != nil {
		return err
	}
	fmt.Fprintln(table, "\nwrote sweep.csv")
	return nil
}
