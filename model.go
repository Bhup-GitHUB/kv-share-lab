package main

type shape struct {
	layers  int
	kvHeads int
	headDim int
}

type preset struct {
	name string
	own  float64
	bits int
}

var defaultShape = shape{layers: 32, kvHeads: 8, headDim: 128}

var presets = []preset{
	{name: "normal", own: 1, bits: 16},
	{name: "shared", own: 0.625, bits: 16},
	{name: "shared-8bit", own: 0.625, bits: 8},
}
