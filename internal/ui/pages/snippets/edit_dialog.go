// Package snippets keeps saved commands and runs them: on this server,
// in its terminal, or on many servers at once.
package snippets

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/xmhrnx/serverus/internal/domain"
)

// EditDialog adds and edits snippets.
type EditDialog struct {
	open    bool
	editing domain.Snippet
	isNew   bool
	err     string
	onSave  func(domain.Snippet) error

	name, command, description *input.Input
	cancel, save               *giode.ButtonElement
	dialog                     *dialog.Dialog
}

// Add opens the editor for a new snippet.
func (d *EditDialog) Add() { d.load(domain.Snippet{ID: domain.NewID()}, true) }

// Edit opens the editor for s.
func (d *EditDialog) Edit(s domain.Snippet) { d.load(s, false) }

func (d *EditDialog) load(s domain.Snippet, isNew bool) {
	d.editing, d.isNew, d.err = s, isNew, ""
	d.name.SetText(s.Name)
	d.command.SetText(s.Command)
	d.description.SetText(s.Description)
	d.open = true
	d.name.Focus()
}
