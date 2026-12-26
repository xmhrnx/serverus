package ops

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

type windowsFirewall struct {
	On    bool   `json:"on"`
	In    string `json:"in"` // what happens to connections without a rule
	Rules []struct {
		ID      string `json:"i"`
		Name    string `json:"n"`
		Action  string `json:"a"`
		Proto   string `json:"p"`
		Ports   string `json:"l"`
		Address string `json:"r"`
	} `json:"rules"`
}

// windowsFirewallStatus lists the enabled incoming rules. Their ports and
// addresses are read all at once, as asking for each rule's takes
// minutes.
const windowsFirewallStatus = `$p=@{};Get-NetFirewallPortFilter|%{$p[$_.InstanceID]=$_}
$a=@{};Get-NetFirewallAddressFilter|%{$a[$_.InstanceID]=$_}
$f=@(Get-NetFirewallProfile|?{"$($_.Enabled)" -eq 'True'})
$r=@(Get-NetFirewallRule -Enabled True -Direction Inbound|%{$q=$p[$_.InstanceID]
@{i=$_.Name;n=$_.DisplayName;a="$($_.Action)";p="$($q.Protocol)";l=(@($q.LocalPort) -join ',');r=(@($a[$_.InstanceID].RemoteAddress) -join ', ')}})
@{on=($f.Count -gt 0);in="$(@($f|%{$_.DefaultInboundAction})[0])";rules=$r}|ConvertTo-Json -Compress -Depth 4`

func (f Firewall) statusWindows(ctx context.Context) (FirewallStatus, error) {
	w, err := windowsJSON[windowsFirewall](ctx, f.Exec, windowsFirewallStatus)
	if err != nil {
		return FirewallStatus{}, err
	}
	return w.status(), nil
}

func (w windowsFirewall) status() FirewallStatus {
	st := FirewallStatus{Tool: "Windows firewall", Active: w.On, Default: "block"}
	if w.In == "Allow" {
		st.Default = "allow"
	}
	for _, r := range w.Rules {
		rule := FirewallRule{ID: r.ID, To: r.Name, Action: "ALLOW", From: r.Address}
		if r.Action == "Block" {
			rule.Action = "DENY"
		}
		if r.Ports != "" && r.Ports != "Any" {
			rule.To = fmt.Sprintf("%s/%s  ·  %s", r.Ports, strings.ToLower(r.Proto), r.Name)
		}
		if r.Address == "Any" || r.Address == "" {
			rule.From = "Anywhere"
		}
		st.Rules = append(st.Rules, rule)
	}
	return st
}

var windowsPort = regexp.MustCompile(`^(\d{1,5})(?::(\d{1,5}))?(?:/(tcp|udp))?$`)

func (f Firewall) allowWindows(ctx context.Context, port, from string, deny bool) error {
	m := windowsPort.FindStringSubmatch(port)
	if m == nil {
		return errors.New("enter a port like 443/tcp or a range like 8000:8100/tcp")
	}
	local, protos := m[1], []string{"TCP", "UDP"}
	if m[2] != "" {
		local += "-" + m[2]
	}
	if m[3] != "" {
		protos = []string{strings.ToUpper(m[3])}
	}
	action := "Allow"
	if deny {
		action = "Block"
	}
	var script strings.Builder
	for _, p := range protos {
		fmt.Fprintf(&script, "$null=New-NetFirewallRule -DisplayName 'Serverus %s %s' -Direction Inbound -Action %s -Protocol %s -LocalPort %s", local, p, action, p, local)
		if from != "" {
			script.WriteString(" -RemoteAddress " + transport.PowerShellQuote(from))
		}
		script.WriteString("\n")
	}
	_, err := runWindows(ctx, f.Exec, script.String(), nil)
	return err
}

// windowsFirewallOn first allows the port this connection came in on, so
// it isn't cut.
const windowsFirewallOn = `if($env:SSH_CONNECTION){$p=($env:SSH_CONNECTION -split ' ')[3]
if(!(Get-NetFirewallRule -Name Serverus-SSH -ErrorAction SilentlyContinue)){$null=New-NetFirewallRule -Name Serverus-SSH -DisplayName 'Serverus SSH' -Direction Inbound -Action Allow -Protocol TCP -LocalPort $p}}
Set-NetFirewallProfile -All -Enabled True`

func (f Firewall) setActiveWindows(ctx context.Context, on bool) error {
	script := "Set-NetFirewallProfile -All -Enabled False"
	if on {
		script = windowsFirewallOn
	}
	_, err := runWindows(ctx, f.Exec, script, nil)
	return err
}
