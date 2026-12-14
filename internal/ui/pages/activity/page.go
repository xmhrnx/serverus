// Package activity shows the activity log: what Serverus did on which
// server, when, and whether it worked, searchable and exportable.
package activity

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	picker "github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/audit"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

// Page lists the activity log, newest first.
type Page struct {
	env    *env.Env
	filter *widgets.SearchField
	show   *segmented.Control
	export *giode.ButtonElement
	list   *giode.VirtualListElement
	shown  []audit.Entry
}

// visible is the log after the search and the filter.
func (p *Page) visible() []audit.Entry {
	q := strings.ToLower(strings.TrimSpace(p.filter.Text()))
	failures := p.show.Selected() == 1
	var out []audit.Entry
	for _, e := range p.env.Activity.Entries() {
		if failures && e.OK() {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Server+" "+e.Action+" "+e.Detail+" "+e.Error), q) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// when is a time as the log shows it: the time today, the date before.
func when(t time.Time) string {
	if y, m, d := t.Date(); time.Now().Year() == y && time.Now().YearDay() == t.YearDay() && m == t.Month() && d == t.Day() {
		return t.Format("15:04:05")
	}
	return t.Format("2 Jan 15:04")
}

// exportCSV saves what's shown as a CSV file.
func (p *Page) exportCSV() {
	entries := p.visible()
	name := "serverus-activity-" + time.Now().Format("2006-01-02") + ".csv"
	go func() {
		w, err := picker.Save(context.Background(), p.env.App, name)
		if err != nil {
			return
		}
		err = audit.WriteCSV(w, entries)
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		p.env.App.Post(func() {
			if err != nil {
				p.env.Fail("Export the activity", err)
				return
			}
			p.env.Success(fmt.Sprintf("Exported %d entries", len(entries)))
		})
	}()
}
