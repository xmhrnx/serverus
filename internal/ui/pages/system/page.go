// Package system is a server's administration page: software updates,
// the system journal, users and who's signed in, the firewall, and
// scheduled jobs, each a section of its own.
package system

import (
	"context"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// section is one part of the page.
type section interface {
	giode.Element
}

// Page is the System page of one server.
type Page struct {
	env      *env.Env
	session  *session.Session
	tabs     *segmented.Control
	sections []section

	form     *dialogs.FormDialog // a value or two: a password, a rule
	userForm *dialogs.FormDialog
	ruleForm *dialogs.FormDialog
	editor   *textDialog
	output   *dialogs.OutputDialog
}

// New returns the page for s.
func New(e *env.Env, s *session.Session) *Page {
	p := &Page{env: e, session: s}
	p.tabs = giode.Input.Segmented("Updates", "Logs", "Users", "Firewall", "Schedule").Styles(giode.Styles{FontSize: theme.TextSm})
	p.form = dialogs.NewFormDialog(e, "Save", []dialogs.Field{{Label: "New password", Placeholder: "At least 8 characters", Secret: true}}, "")
	p.userForm = dialogs.NewFormDialog(e, "Add user", []dialogs.Field{
		{Label: "User name", Hint: "Lowercase letters, digits, - and _", Placeholder: "hermione"},
		{Label: "Password", Placeholder: "Leave empty to set one later", Secret: true},
	}, "Administrator: may use sudo")
	p.ruleForm = dialogs.NewFormDialog(e, "Add rule", []dialogs.Field{
		{Label: "Port", Hint: "A port and protocol (443/tcp), a range (8000:8100/tcp) or a service (https)", Placeholder: "443/tcp"},
		{Label: "From", Hint: "An address or network; empty for anywhere", Placeholder: "192.168.1.0/24"},
	}, "Deny instead of allow")
	p.editor = newTextDialog(e)
	p.output = dialogs.NewOutputDialog(e)
	p.sections = []section{newUpdates(p), newLogs(p), newUsers(p), newFirewall(p), newSchedule(p)}
	return p
}

// exec is the server's command runner.
func (p *Page) exec() (transport.Executor, bool) {
	ex, err := p.session.Executor()
	return ex, err == nil
}

// act runs work, records it in the activity log as action on detail,
// tells the user how it went and then runs after (a reload).
func (p *Page) act(action, detail, success string, work func(ctx context.Context) error, after func()) {
	server := p.session.Server().Name
	p.env.Async(func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		return work(ctx)
	}, func(err error) {
		p.env.Record(server, action, detail, err)
		if err != nil {
			p.env.Fail(action, err)
		} else if success != "" {
			p.env.Success(success)
		}
		if after != nil {
			after()
		}
	})
}

// Layout draws the page.
func (p *Page) Layout(gtx layout.Context) layout.Dimensions {
	pad := giode.UniformInset(theme.Space4)
	if giode.Compact() {
		pad = giode.UniformInset(theme.Space2)
	}
	tabs := giode.Element(p.tabs)
	if giode.Compact() {
		tabs = giode.Scroll(func() giode.Element { return p.tabs }, giode.Styles{ScrollBar: giode.ScrollBar{Hidden: true}}).Axis(giode.Horizontal)
	}
	return widgets.WithOverlays(giode.Stack(giode.Styles{Width: -1, Height: -1, Padding: pad, Gap: theme.Space3},
		tabs,
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Height: -1}, p.sections[p.tabs.Selected()]),
	), p.form, p.userForm, p.ruleForm, p.editor, p.output).Layout(gtx)
}
