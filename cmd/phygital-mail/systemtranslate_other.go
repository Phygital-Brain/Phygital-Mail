//go:build !darwin

package main

import "github.com/Phygital-Brain/phygital-mail/core"

// systemTranslator: only macOS offers its own translation.
func systemTranslator() core.SystemTranslator { return nil }
