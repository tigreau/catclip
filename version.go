// Package catclip embeds the source version of catclip, a command-line tool
// that copies code context for AI assistants and writes their replies back
// into a project. The command is in cmd/catclip, the application in
// internal/catclip and the reusable file clipboard package in fileclip.
//
// VERSION must stay at the repository root because the install scripts and
// release tooling read it there, and go:embed cannot reach a parent
// directory. Release binaries set their version with -ldflags instead.
package catclip

import _ "embed"

// SourceVersion is the content of the repository VERSION file.
//
//go:embed VERSION
var SourceVersion string
