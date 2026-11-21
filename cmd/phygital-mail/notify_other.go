//go:build !darwin

package main

import "github.com/Phygital-Brain/phygital-mail/app"

func (*platform) notificationAvatar(app.Notification) []byte     { return nil }
func notificationAvatar(backendService, app.Notification) []byte { return nil }
