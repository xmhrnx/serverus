// Package system is a server's administration page: software updates,
// the system journal, users and who's signed in, the firewall, and
// scheduled jobs, each a section of its own.
package system

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/transport"
	"github.com/xmhrnx/serverus/internal/ui/dialogs"
	"github.com/xmhrnx/serverus/internal/ui/env"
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
		ctx, cancel := formContext()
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

// formContext bounds what a form or an action does, including the time
// the user takes to answer when sudo wants a password.
func formContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Minute)
}
