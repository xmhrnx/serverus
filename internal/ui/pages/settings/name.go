package settings

// Name is the selected option's name.
func (s *Swatches) Name() string {
	for _, o := range s.options {
		if o.id == s.selected {
			return o.name
		}
	}
	return ""
}
