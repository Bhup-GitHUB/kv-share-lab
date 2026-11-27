package main

import "math"

const bytesPerGB = 1e9

func kvPerToken(s shape, p preset) float64 {
	return 2 * float64(s.layers) * p.own * float64(s.kvHeads) * float64(s.headDim) * float64(p.bits/8)
}

func kvBytes(s shape, p preset, tokens int) float64 {
	return kvPerToken(s, p) * float64(tokens)
}

func maxContext(s shape, p preset, budgetBytes float64) float64 {
	return math.Floor(budgetBytes / kvPerToken(s, p))
}
