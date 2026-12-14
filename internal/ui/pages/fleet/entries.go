package fleet

// entries ranks the connected servers by what of returns; an entry
// with a negative value has nothing to rank and is left out.
func (p *Page) entries(of func(row) entry) []entry {
	var out []entry
	for _, r := range liveRows(p.rows()) {
		e := of(r)
		if e.value < 0 {
			continue
		}
		e.r = r
		out = append(out, e)
	}
	return out
}
