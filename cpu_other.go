//go:build !darwin && !linux

package main

func cpuNS() int64 { panic("experiment 003 requires Linux or macOS process CPU accounting") }
