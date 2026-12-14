// Package overview is the server dashboard: system information, live
// CPU, memory, disk, network and temperature readings, their recent
// history, and summaries of processes, services and containers, as
// cards the user arranges.
package overview

import (
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/serverus/internal/session"
	"github.com/xmhrnx/serverus/internal/ui/dashboard"
	"github.com/xmhrnx/serverus/internal/ui/env"
)

// Links open other parts of the app from cards.
type Links struct {
	// Open shows another page of the server: "processes", "services"
	// or "docker".
	Open func(page string)
	// Edit opens the server editor.
	Edit func()
}

// Page is the dashboard of one server.
type Page struct {
	env     *env.Env
	session *session.Session
	board   *dashboard.Board
	scroll  *scroll.Scroll
}
