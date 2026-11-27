package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"text/tabwriter"
)

const usage = "usage: kv-share-lab <size|budget|ttft|compare|sweep> [flags]"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	switch command {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	case "size", "budget", "ttft", "compare", "sweep":
	default:
		return fmt.Errorf("unknown command %q\n%s", command, usage)
	}

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	s := defaultShape
	flags.IntVar(&s.layers, "layers", s.layers, "transformer layers")
	flags.IntVar(&s.kvHeads, "kv-heads", s.kvHeads, "KV heads per layer")
	flags.IntVar(&s.headDim, "head-dim", s.headDim, "dimensions per head")
	custom := presets[0]
	custom.name = "custom"
	if command == "sweep" {
		flags.IntVar(&custom.bits, "kv-bits", custom.bits, "bits per KV value (8 or 16)")
	} else {
		flags.Float64Var(&custom.own, "own", custom.own, "add a custom row with this KV ownership fraction")
		flags.IntVar(&custom.bits, "kv-bits", custom.bits, "add a custom row with 8 or 16 bits per KV value")
	}
	var context, prompt, output int
	var memGB, msPerPass float64
	if command == "size" || command == "sweep" {
		flags.IntVar(&context, "context", 8000, "context tokens")
	}
	if command == "budget" || command == "compare" {
		flags.Float64Var(&memGB, "mem-gb", 1, "KV cache budget in GB (1 GB = 1 billion bytes)")
	}
	if command == "ttft" || command == "compare" || command == "sweep" {
		flags.IntVar(&prompt, "prompt", 2000, "prompt tokens")
		flags.Float64Var(&msPerPass, "ms-per-pass", 0.01, "milliseconds per layer pass")
	}
	if command == "ttft" {
		flags.IntVar(&output, "output", 200, "output tokens")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Printf("usage: kv-share-lab %s [flags]\n", command)
			flags.SetOutput(os.Stdout)
			flags.PrintDefaults()
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if s.layers < 1 || s.kvHeads < 1 || s.headDim < 1 {
		return errors.New("layers, kv-heads and head-dim must be positive")
	}
	if !(custom.own > 0 && custom.own <= 1) {
		return errors.New("own must be greater than 0 and at most 1")
	}
	if custom.bits != 8 && custom.bits != 16 {
		return errors.New("kv-bits must be 8 or 16")
	}
	if context < 0 || prompt < 0 || output < 0 {
		return errors.New("token counts must be nonnegative")
	}
	if !(memGB >= 0 && memGB <= math.MaxFloat64/bytesPerGB) {
		return errors.New("mem-gb must be a finite nonnegative budget")
	}
	if !(msPerPass >= 0 && msPerPass <= math.MaxFloat64) {
		return errors.New("ms-per-pass must be finite and nonnegative")
	}

	models := presets
	hasCustom := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "own" || f.Name == "kv-bits" {
			hasCustom = true
		}
	})
	if hasCustom && command != "sweep" {
		models = append(models, custom)
	}

	table := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	switch command {
	case "size":
		size(table, s, models, context)
	case "budget":
		budget(table, s, models, memGB)
	case "ttft":
		ttft(table, s, models, prompt, output, msPerPass)
	case "compare":
		compare(table, s, models, memGB, prompt, msPerPass)
	case "sweep":
		if err := sweep(table, s, custom.bits, context, prompt, msPerPass); err != nil {
			return fmt.Errorf("sweep.csv: %w", err)
		}
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(os.Stdout, "\nApple reports the sharing fractions and omits layer counts. The model shape is illustrative.")
	return err
}
