package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/xmhrnx/serverus/internal/transport"
)

type windowsDisk struct {
	Number     int    `json:"n"`
	Model      string `json:"m"`
	Size       int64  `json:"s"`
	Bus        string `json:"b"`
	Partitions []struct {
		Path   string   `json:"p"` // \\?\Volume{...}\, the same whatever the letter
		Size   int64    `json:"s"`
		FSType string   `json:"f"`
		Label  string   `json:"t"`
		Free   int64    `json:"a"`
		System bool     `json:"o"`
		Dirs   []string `json:"d"`
	} `json:"v"`
}

const windowsDrives = `$v=@{};Get-Volume|%{$v[$_.UniqueId]=$_}
$g='\\?\Volume*'
ConvertTo-Json -Compress -Depth 5 -InputObject @(Get-Disk|Sort-Object Number|%{$k=$_
@{n=$k.Number;m=$k.FriendlyName;s=$k.Size;b="$($k.BusType)";v=@(Get-Partition -DiskNumber $k.Number -ErrorAction SilentlyContinue|%{$w=@($_.AccessPaths|?{$_ -like $g})[0]
if($w -and $v[$w]){$q=$v[$w];@{p=$w;s=$_.Size;f="$($q.FileSystem)";t="$($q.FileSystemLabel)";a=$q.SizeRemaining;o=[bool]($_.IsBoot -or $_.IsSystem);d=@($_.AccessPaths|?{$_ -notlike $g})}}})}})`

func (d Drives) listWindows(ctx context.Context) ([]Drive, error) {
	disks, err := windowsJSON[[]windowsDisk](ctx, d.Exec, windowsDrives)
	if err != nil {
		return nil, err
	}
	drives := make([]Drive, 0, len(disks))
	for _, w := range disks {
		drives = append(drives, w.drive())
	}
	externalFirst(drives)
	return drives, nil
}

func (w windowsDisk) drive() Drive {
	d := Drive{Name: fmt.Sprintf("Disk %d", w.Number), Path: fmt.Sprintf("Disk %d", w.Number), Size: w.Size, Model: strings.TrimSpace(w.Model), Transport: strings.ToLower(w.Bus)}
	if d.Transport == "sd" {
		d.Transport = "mmc"
	}
	d.Removable = d.Transport == "usb" || d.Transport == "mmc"
	for i, p := range w.Partitions {
		v := Volume{Name: fmt.Sprintf("Volume %d", i+1), Path: p.Path, Size: p.Size, FSType: strings.ToLower(p.FSType), Label: p.Label, OS: p.System}
		if len(p.Dirs) > 0 {
			v.MountPoint, v.Avail, v.Used = p.Dirs[0], p.Free, max(0, p.Size-p.Free)
		}
		d.Volumes = append(d.Volumes, v)
	}
	return d
}

// mountWindows gives v the next free drive letter.
func (d Drives) mountWindows(ctx context.Context, v Volume) (string, error) {
	return runWindows(ctx, d.Exec, "$w="+transport.PowerShellQuote(v.Path)+`
$p=Get-Partition|?{$_.AccessPaths -contains $w}
if(!$p){throw 'the volume is gone'}
$p|Add-PartitionAccessPath -AssignDriveLetter
"$((Get-Partition|?{$_.AccessPaths -contains $w}).DriveLetter):\"`, nil)
}

// unmountWindows takes v's drive letter away and dismounts it, so the
// drive can be unplugged. Files still open on it are cut off.
func (d Drives) unmountWindows(ctx context.Context, v Volume) error {
	if v.System() {
		return errors.New("Windows runs from " + v.Title())
	}
	_, err := runWindows(ctx, d.Exec, "mountvol.exe "+transport.PowerShellQuote(v.MountPoint)+" /P;exit $LASTEXITCODE", nil)
	return err
}
