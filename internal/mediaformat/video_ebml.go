package mediaformat

// EBML identifiers retain their length marker. Element sizes omit it.
func (p *videoProbe) vint(pos, end int64, id bool) (uint64, int64, bool, bool) {
	h := p.get(pos, 1, end)
	if h == nil || h[0] == 0 {
		return 0, 0, false, false
	}
	mask := byte(128)
	n := 1
	for h[0]&mask == 0 {
		mask >>= 1
		n++
	}
	if id && n > 4 {
		return 0, 0, false, false
	}
	b := p.get(pos, n, end)
	if b == nil {
		return 0, 0, false, false
	}
	v := uint64(b[0])
	if !id {
		v &= uint64(mask - 1)
	}
	for _, c := range b[1:] {
		v = v<<8 | uint64(c)
	}
	return v, int64(n), !id && v == (uint64(1)<<(7*n))-1, true
}

type videoElement struct {
	id         uint64
	start, end int64
}

func (p *videoProbe) element(pos, end int64) (videoElement, bool) {
	id, n, _, ok := p.vint(pos, end, true)
	if !ok {
		return videoElement{}, false
	}
	size, k, unknown, ok := p.vint(pos+n, end, false)
	if !ok {
		return videoElement{}, false
	}
	start := pos + n + k
	if unknown {
		if id != 0x18538067 && id != 0x1f43b675 {
			return videoElement{}, false
		}
		size = uint64(end - start)
	}
	if size > uint64(end-start) {
		return videoElement{}, false
	}
	return videoElement{id, start, start + int64(size)}, true
}
func (p *videoProbe) ebmlTrack(pos, end int64, level int) bool {
	ids := [...]uint64{0x1654ae6b, 0xae, 0x83}
	for pos < end {
		e, ok := p.element(pos, end)
		if !ok {
			return false
		}
		if e.id == ids[level] {
			if level == 2 {
				n := e.end - e.start
				if n > 0 && n <= 8 {
					var v uint64
					for _, b := range p.get(e.start, int(n), e.end) {
						v = v<<8 | uint64(b)
					}
					if v == 1 {
						return true
					}
				}
			} else if p.ebmlTrack(e.start, e.end, level+1) {
				return true
			}
		}
		pos = e.end
	}
	return false
}
func (p *videoProbe) matroska() string {
	header, ok := p.element(0, p.size)
	if !ok {
		return ""
	}
	name := ""
	for pos := header.start; pos < header.end; {
		e, ok := p.element(pos, header.end)
		if !ok {
			return ""
		}
		if e.id == 0x4282 && e.end-e.start <= 8 {
			switch string(p.get(e.start, int(e.end-e.start), e.end)) {
			case "matroska":
				name = "MKV"
			case "webm":
				name = "WebM"
			}
		}
		pos = e.end
	}
	if name == "" {
		return ""
	}
	for pos := header.end; pos < p.size; {
		e, ok := p.element(pos, p.size)
		if !ok {
			return ""
		}
		if e.id == 0x18538067 && p.ebmlTrack(e.start, e.end, 0) {
			return name
		}
		pos = e.end
	}
	return ""
}
