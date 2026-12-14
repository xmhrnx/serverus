package drives

// Busy reports whether an action is running on the device at path.
func (p *Page) Busy(path string) bool { return p.busy[path] }
