package main

import (
	"math/rand"
	"slices"
)

func interval(d [24]float64) (float64, float64) {
	rng := rand.New(rand.NewSource(88003))
	var a [10000]float64
	for i := range a {
		for g := range 2 {
			for range 12 {
				a[i] += d[2*rng.Intn(12)+g]
			}
		}
		a[i] /= 24
	}
	slices.Sort(a[:])
	return a[249], a[9749]
}
func decision(lo, hi, ql, qh, threshold float64) string {
	if hi <= threshold || qh < -5 {
		return "against"
	}
	if lo > threshold && ql >= -5 {
		return "supported"
	}
	return "unresolved"
}
