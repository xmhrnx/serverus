package ops

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// checkMac lists Homebrew's outdated packages and Apple's updates.
// Without scan it uses what macOS found when it last looked, as looking
// takes up to a minute.
func (u Updates) checkMac(ctx context.Context) (Pending, error) {
	const script = macPath + `command -v brew >/dev/null && { echo @@brew; HOMEBREW_NO_AUTO_UPDATE=1 brew outdated --verbose 2>/dev/null; }
echo @@apple; softwareupdate --list --no-scan 2>&1; exit 0`
	out, err := run(ctx, u.Exec, "sh -c "+Quote(script))
	if err != nil {
		return Pending{}, err
	}
	return parseMacUpdates(out), nil
}

var (
	brewLine  = regexp.MustCompile(`^(\S+) \((.+)\) (?:<|!=) (\S+)`)
	appleItem = regexp.MustCompile(`^\* (?:Label: )?(.+)$`)
	appleInfo = regexp.MustCompile(`Version: ([^,]+)`)
)

func parseMacUpdates(out string) Pending {
	_, sections := cutSections(out)
	p := Pending{Manager: "softwareupdate"}
	if brew, ok := sections["brew"]; ok {
		p.Manager = "Homebrew and softwareupdate"
		for line := range strings.SplitSeq(brew, "\n") {
			if m := brewLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				p.Updates = append(p.Updates, Update{Name: m[1], From: m[2], To: m[3]})
			}
		}
	}
	apple := false
	for line := range strings.SplitSeq(sections["apple"], "\n") {
		line = strings.TrimSpace(line)
		if m := appleItem.FindStringSubmatch(line); m != nil {
			p.Updates = append(p.Updates, Update{Name: m[1], Security: strings.Contains(m[1], "Security")})
			apple = true
		} else if m := appleInfo.FindStringSubmatch(line); m != nil && apple {
			p.Updates[len(p.Updates)-1].To = m[1]
			apple = false
		}
	}
	return p
}

func (u Updates) refreshMac(ctx context.Context) error {
	_, err := run(ctx, u.Exec, "sh -c "+Quote(macPath+"command -v brew >/dev/null && { brew update -q || exit 1; }; softwareupdate --list >/dev/null"))
	return err
}

// brewName is a Homebrew package's name, always lowercase; Apple's
// labels, like "Safari17.5-17.5" and "macOS Sonoma 14.5-23F79", aren't.
var brewName = regexp.MustCompile(`^[a-z0-9][a-z0-9@+_./-]*$`)

// upgradeMac installs Homebrew's updates as the user, since brew refuses
// to run as root, and Apple's as root.
func (u Updates) upgradeMac(ctx context.Context, names []string) (string, error) {
	pending := names
	if len(names) == 0 {
		p, err := u.checkMac(ctx)
		if err != nil {
			return "", err
		}
		for _, up := range p.Updates {
			pending = append(pending, up.Name)
		}
	}
	brew, apple := "", ""
	for _, n := range pending {
		if brewName.MatchString(n) {
			brew += " " + Quote(n)
		} else {
			apple += " " + Quote(n)
		}
	}
	var out string
	var brewErr, appleErr error
	if brew != "" {
		out, brewErr = run(ctx, u.Exec, "sh -c "+Quote(macPath+"HOMEBREW_NO_AUTO_UPDATE=1 brew upgrade"+brew+" 2>&1"))
	}
	if apple != "" {
		var more string
		more, appleErr = runAsRoot(ctx, u.Exec, "softwareupdate --install"+apple+" 2>&1")
		out += more
	}
	return out, errors.Join(brewErr, appleErr)
}
