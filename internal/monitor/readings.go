package monitor

import "strings"

// HottestSensor returns the warmest sensor, ok false when there is none.
func (s Snapshot) HottestSensor() (Sensor, bool) {
	if len(s.Sensors) == 0 {
		return Sensor{}, false
	}
	best := s.Sensors[0]
	for _, x := range s.Sensors[1:] {
		if x.Celsius > best.Celsius {
			best = x
		}
	}
	return best, true
}

// RootDisk returns the file system mounted at "/", Windows' usual C: or, without
// either, the largest one.
func (s Snapshot) RootDisk() (DiskUsage, bool) {
	var best DiskUsage
	found := false
	for _, d := range s.Disks {
		if d.Mount == "/" || strings.EqualFold(strings.TrimSuffix(d.Mount, `\`), "C:") {
			return d, true
		}
		if !found || d.Total > best.Total {
			best, found = d, true
		}
	}
	return best, found
}
