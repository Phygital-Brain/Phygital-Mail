//go:build !darwin

package main

import "github.com/Phygital-Brain/phygital-mail/core"

// appleIntelligence: only macOS offers on-device Apple Intelligence.
func appleIntelligence() core.AppleIntelligence { return nil }
