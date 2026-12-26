package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// macDrives prints diskutil's list as JSON, the free space of what's
// mounted, and each disk's hardware.
const macDrives = `diskutil list -plist | plutil -convert json -o - - || exit 1
echo; echo @@df; df -Pk
for d in $(diskutil list | sed -n 's|^/dev/\(disk[0-9]*\).*|\1|p'); do echo; echo "@@$d"; diskutil info -plist $d | plutil -convert json -o - -; done; echo; exit 0`

type macPartition struct {
	ID         string `json:"DeviceIdentifier"`
	Size       int64
	Content    string
	Name       string `json:"VolumeName"`
	UUID       string `json:"VolumeUUID"`
	MountPoint string
	Used       int64 `json:"CapacityInUse"`
	Snapshots  []struct {
		MountPoint string `json:"SnapshotMountPoint"`
	} `json:"MountedSnapshots"`
}

type macDisk struct {
	macPartition
	Partitions []macPartition
	Volumes    []macPartition `json:"APFSVolumes"`
	Stores     []struct {
		ID string `json:"DeviceIdentifier"`
	} `json:"APFSPhysicalStores"`
}

type macDiskInfo struct {
	MediaName   string
	BusProtocol string
	Internal    bool
	Removable   bool `json:"RemovableMedia"`
}

func (d Drives) listMac(ctx context.Context) ([]Drive, error) {
	out, err := run(ctx, d.Exec, "LC_ALL=C sh -c "+Quote(macDrives))
	if err != nil {
		return nil, err
	}
	return parseDiskutil(out)
}

var wholeDisk = regexp.MustCompile(`^disk\d+`)

func parseDiskutil(out string) ([]Drive, error) {
	list, sections := cutSections(out)
	var doc struct {
		Disks []macDisk `json:"AllDisksAndPartitions"`
	}
	if err := json.Unmarshal([]byte(list), &doc); err != nil {
		return nil, fmt.Errorf("reading diskutil: %w", err)
	}
	avail := map[string]int64{}
	for line := range strings.SplitSeq(sections["df"], "\n") {
		if f := strings.Fields(line); len(f) >= 6 {
			kb, _ := strconv.ParseInt(f[3], 10, 64)
			avail[strings.Join(f[5:], " ")] = kb * 1024
		}
	}
	volume := func(p macPartition, fs string) Volume {
		v := Volume{Name: p.ID, Path: "/dev/" + p.ID, Size: p.Size, FSType: fs, Label: p.Name, UUID: p.UUID, MountPoint: p.MountPoint}
		for _, s := range p.Snapshots {
			if v.MountPoint == "" {
				v.MountPoint = s.MountPoint // macOS runs from a snapshot of its volume
			}
		}
		if v.Mounted() {
			v.Avail = avail[v.MountPoint]
			v.Used = p.Used
			if v.Used == 0 {
				v.Used = max(0, v.Size-v.Avail)
			}
		}
		return v
	}
	var drives []Drive
	byName := map[string]int{}
	for _, b := range doc.Disks {
		var info macDiskInfo
		_ = json.Unmarshal([]byte(sections[b.ID]), &info) // the drive's details are extras
		if len(b.Stores) > 0 || info.BusProtocol == "Disk Image" {
			continue
		}
		drv := Drive{
			Name: b.ID, Path: "/dev/" + b.ID, Size: b.Size, Model: strings.TrimSpace(info.MediaName),
			Transport: macTransport(info.BusProtocol), Removable: info.Removable || !info.Internal && info.BusProtocol != "",
		}
		if len(b.Partitions) == 0 && (b.Name != "" || b.MountPoint != "") {
			drv.Volumes = append(drv.Volumes, volume(b.macPartition, macFS(b.Content)))
		}
		for _, p := range b.Partitions {
			if fs := macFS(p.Content); fs != "" {
				drv.Volumes = append(drv.Volumes, volume(p, fs))
			}
		}
		byName[b.ID] = len(drives)
		drives = append(drives, drv)
	}
	// An APFS container is listed as a disk of its own; its volumes
	// belong to the drive its partition is on.
	for _, b := range doc.Disks {
		if len(b.Stores) == 0 {
			continue
		}
		i, ok := byName[wholeDisk.FindString(b.Stores[0].ID)]
		if !ok {
			continue
		}
		for _, p := range b.Volumes {
			v := volume(p, "apfs")
			if hiddenMacVolume(v) {
				continue
			}
			drives[i].Volumes = append(drives[i].Volumes, v)
		}
	}
	externalFirst(drives)
	return drives, nil
}

// hiddenMacVolume reports the volumes macOS makes next to its own.
func hiddenMacVolume(v Volume) bool {
	if strings.HasPrefix(v.MountPoint, "/System/Volumes/") {
		return v.MountPoint != "/System/Volumes/Data"
	}
	return !v.Mounted() && slices.Contains([]string{"Preboot", "Recovery", "VM", "Update", "xART", "Hardware", "iSCPreboot"}, v.Label)
}

func macTransport(bus string) string {
	switch bus {
	case "USB", "SATA":
		return strings.ToLower(bus)
	case "PCI-Express", "Apple Fabric":
		return "nvme"
	case "Secure Digital":
		return "mmc"
	}
	return ""
}

// macFS is the file system a partition type holds, "" for partitions
// that aren't for files.
func macFS(content string) string {
	switch content {
	case "Apple_HFS", "Apple_HFSX":
		return "hfsplus"
	case "EFI", "DOS_FAT_16", "DOS_FAT_32", "Windows_FAT_16", "Windows_FAT_32":
		return "vfat"
	case "Windows_NTFS", "Microsoft Basic Data":
		return "exFAT or NTFS" // the type is the same for both
	case "", "Apple_APFS", "Apple_APFS_ISC", "Apple_APFS_Recovery", "Apple_Boot", "Apple_Free", "Apple_partition_map", "Apple_CoreStorage", "Microsoft Reserved", "Linux_LVM":
		return ""
	}
	return content
}

func (d Drives) mountMac(ctx context.Context, v Volume, dir string) (string, error) {
	cmd := "diskutil mount " + Quote(v.Path)
	if dir != "" {
		cmd = "mkdir -p " + Quote(dir) + " && diskutil mount -mountPoint " + Quote(dir) + " " + Quote(v.Path)
	}
	if _, err := runPrivileged(ctx, d.Exec, cmd); err != nil {
		return "", err
	}
	out, err := run(ctx, d.Exec, "diskutil info "+Quote(v.Path)+" | sed -n 's/^ *Mount Point: *//p'")
	return strings.TrimSpace(out), err
}

var dissenter = regexp.MustCompile(`dissented by PID (\d+) \((.*?)\)`)

func (d Drives) unmountMac(ctx context.Context, v Volume, force bool) error {
	cmd := "diskutil unmount "
	if force {
		cmd += "force "
	}
	_, err := runPrivileged(ctx, d.Exec, cmd+Quote(v.Path)+" 2>&1")
	if err == nil || force {
		return err
	}
	found := dissenter.FindAllStringSubmatch(err.Error(), -1)
	if len(found) == 0 && !isBusy(err) {
		return err
	}
	busy := &BusyError{Volume: v, Targets: []string{v.MountPoint}}
	for _, m := range found {
		if pid, _ := strconv.Atoi(m[1]); pid > 1 { // 0 is the kernel
			busy.Users = append(busy.Users, DriveUser{PID: pid, Name: m[2][strings.LastIndexByte(m[2], '/')+1:], Path: v.MountPoint})
		}
	}
	return busy
}
