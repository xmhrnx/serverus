package shell

import (
	"github.com/xmhrnx/serverus/internal/domain"
)

// PageKind identifies a page of the server workspace.
type PageKind int

// pageSpec describes a page: its tab and the capability it needs.
type pageSpec struct {
	kind  PageKind
	label string
	icon  string
	needs domain.Capability
}

const (
	PageOverview PageKind = iota
	PageTerminal
	PageFiles
	PageProcesses
	PageServices
	PageSystem
	PageDrives
	PageDocker
	PageTunnels
	PageSnippets
)

var pageSpecs = []pageSpec{
	{PageOverview, "Overview", "gauge", domain.CapExec},
	{PageTerminal, "Terminal", "terminal", domain.CapTerminal},
	{PageFiles, "Files", "folder", domain.CapFiles},
	{PageProcesses, "Processes", "activity", domain.CapExec},
	{PageServices, "Services", "layers", domain.CapExec},
	{PageSystem, "System", "server-cog", domain.CapExec},
	{PageDrives, "Drives", "hard-drive", domain.CapExec},
	{PageDocker, "Docker", "container", domain.CapExec},
	{PageTunnels, "Tunnels", "cable", domain.CapForward},
	{PageSnippets, "Snippets", "scroll-text", domain.CapExec},
}
