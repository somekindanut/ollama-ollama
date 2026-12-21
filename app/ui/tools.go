//go:build windows || darwin

package ui

import "github.com/ollama/ollama/agent/tools"

// eachFetch asks about every web page: opening one can send data in its
// address, so allowing one page doesn't allow the next.
type eachFetch struct{ tools.WebFetch }

func (*eachFetch) ApprovalScopeIn(map[string]any, string) string { return "" }

// search searches without asking: the person turned web search on, and a
// search goes only to ollama.com. What it finds is read like any page.
type search struct{ tools.WebSearch }

func (*search) RequiresApproval(map[string]any, string) bool { return false }
