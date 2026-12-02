// Package activity shows the activity log: what Serverus did on which
// server, when, and whether it worked, searchable and exportable.
package activity

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	picker "github.com/xmhrnx/giode/system/files"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"github.com/xmhrnx/serverus/internal/audit"
	"github.com/xmhrnx/serverus/internal/ui/env"
	"github.com/xmhrnx/serverus/internal/ui/theme"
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

// New returns the page.
func New(e *env.Env) *Page {
	p := &Page{env: e}
	p.filter = widgets.NewSearchField("Search servers, actions and details", nil)
	p.show = giode.Input.Segmented("Everything", "Failures").Styles(giode.Styles{FontSize: theme.TextSm})
	p.export = widgets.Button(widgets.Secondary, "Export CSV", "download").OnClick(p.exportCSV)
	p.list = giode.VirtualList(func() int { return len(p.shown) }, 56, p.row,
		giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).ClickFocusesRow(false)
	return p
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

func (p *Page) row(i int) giode.Element {
	if i >= len(p.shown) {
		return giode.Box(giode.Styles{})
	}
	e := p.shown[i]
	icon, c := "circle-check", theme.Success
	detail := e.Detail
	if e.Action == "Alert" {
		icon, c = "bell-ring", theme.Warning
	}
	if !e.OK() {
		icon, c = "circle-alert", theme.Danger
		if detail != "" {
			detail += "  ·  "
		}
		detail += e.Error
	}
	server := e.Server
	if server == "" {
		server = "Serverus"
	}
	return giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(theme.Space3, 6)},
		theme.Icon(icon, 16, c),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Row(giode.Styles{Gap: theme.Space2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
				giode.Text(e.Action, giode.Styles{Color: theme.Text, FontSize: theme.TextSm, FontWeight: giode.FontWeightMedium}),
				widgets.Pill(server, theme.Muted),
			),
			giode.Text(detail, theme.Caption.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis, FontFamily: theme.Mono, FontSize: theme.TextXS})),
		),
		giode.Text(when(e.Time), theme.Caption.With(giode.Styles{FontFamily: theme.Mono})),
	)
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

// Layout draws the page.
func (p *Page) Layout(gtx layout.Context) layout.Dimensions {
	p.shown = p.visible()
	pad := giode.UniformInset(theme.Space6)
	if giode.Compact() {
		pad = giode.UniformInset(theme.Space3)
	}
	var body giode.Element = p.list
	if len(p.shown) == 0 {
		body = widgets.EmptyState("history", "Nothing here yet", "What Serverus does on your servers shows up here: connections, power, services, processes, files, drives, users, firewall, updates and more.")
	}
	tools := giode.Row(giode.Styles{Width: -1, Gap: theme.Space3, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1, Width: -1, MaxWidth: 420}, p.filter), p.show, giode.Box(giode.Styles{FlexGrow: 1}), p.export)
	if giode.Compact() {
		tools = giode.Stack(giode.Styles{Width: -1, Gap: theme.Space2}, p.filter, giode.Row(giode.Styles{Width: -1, Gap: theme.Space2, Justify: giode.JustifySpaceBetween}, p.show, p.export))
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Padding: pad, Gap: theme.Space4},
		giode.Stack(giode.Styles{Gap: 3},
			giode.Text("Activity", theme.Title.With(giode.Styles{FontSize: theme.Text2XL})),
			giode.Text("Everything Serverus has done on your servers, newest first", theme.Caption)),
		tools,
		widgets.FlushCard(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Padding: giode.UniformInset(6)}, body),
	).Layout(gtx)
}
