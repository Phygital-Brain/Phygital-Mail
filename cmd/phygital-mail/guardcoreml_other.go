//go:build !darwin

package main

// guardCoreML: only macOS has CoreML; Recognition model reads on the CPU.
func guardCoreML() string { return "" }
