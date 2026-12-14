package shell

// openNamed shows the page a dashboard card links to.
func (v *ServerView) openNamed(name string) {
	k, ok := map[string]PageKind{"processes": PageProcesses, "services": PageServices, "docker": PageDocker}[name]
	if ok {
		v.Show(k)
	}
}
