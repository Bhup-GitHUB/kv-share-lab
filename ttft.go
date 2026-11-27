package main

func prefillPasses(s shape, p preset, prompt int) float64 {
	return float64(prompt) * float64(s.layers) * p.own
}

func decodePasses(s shape, output int) float64 {
	return float64(output) * float64(s.layers)
}

func ttftMS(s shape, p preset, prompt int, msPerPass float64) float64 {
	return (prefillPasses(s, p, prompt) + decodePasses(s, 1)) * msPerPass
}
