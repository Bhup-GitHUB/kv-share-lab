package main

import "testing"

func TestPresets(t *testing.T) {
	s := defaultShape
	const (
		context   = 8000
		prompt    = 2000
		output    = 200
		budget    = 655_360_000
		msPerPass = 0.125
	)
	tests := []struct {
		preset       preset
		memoryRatio  float64
		prefillRatio float64
		contextRatio float64
		contextAtGB  float64
	}{
		{presets[0], 1, 1, 1, 7629},
		{presets[1], 0.625, 0.625, 1.6, 12207},
		{presets[2], 5.0 / 16, 0.625, 3.2, 24414},
	}
	for _, test := range tests {
		p := test.preset
		t.Run(p.name, func(t *testing.T) {
			prefill := prefillPasses(s, p, prompt)
			checks := []struct {
				name      string
				got, want float64
			}{
				{"bytes per token", kvPerToken(s, p), 131_072 * test.memoryRatio},
				{"total cache bytes", kvBytes(s, p, context), 1_048_576_000 * test.memoryRatio},
				{"prefill passes", prefill, 64_000 * test.prefillRatio},
				{"decode passes", decodePasses(s, output), 6_400},
				{"first token decode ms", ttftMS(s, p, prompt, msPerPass) - prefill*msPerPass, 4},
				{"exact fit context", maxContext(s, p, budget), 5000 * test.contextRatio},
				{"context rounded down", maxContext(s, p, bytesPerGB), test.contextAtGB},
			}
			for _, check := range checks {
				if check.got != check.want {
					t.Errorf("%s: got %g, want %g", check.name, check.got, check.want)
				}
			}
		})
	}
}
