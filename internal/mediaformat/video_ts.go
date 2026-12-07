package mediaformat

// Recognize a transport stream from its program association and corresponding
// program map. A sync byte or a PES-looking byte string alone is ambiguous.
func (p *videoProbe) transport() bool {
	for _, stride := range []int{188, 192} {
		off := int64(stride - 188)
		h := p.get(off, 1, p.size)
		if h == nil || h[0] != 0x47 {
			continue
		}
		if p.tsPackets(stride) {
			return true
		}
	}
	return false
}

type videoPSI struct {
	data   []byte
	last   byte
	active bool
}

func (p *videoProbe) tsPackets(stride int) bool {
	tables := map[uint16]*videoPSI{0: {}}
	for i := 0; i < 4096; i++ {
		b := p.get(int64(i*stride+stride-188), 188, p.size)
		if b == nil || b[0] != 0x47 {
			return false
		}
		pid := uint16(b[1]&31)<<8 | uint16(b[2])
		table := tables[pid]
		if table == nil || b[3]&16 == 0 {
			continue
		}
		if b[1]&128 != 0 || b[3]&192 != 0 {
			table.active = false
			continue
		}
		start := 4
		if b[3]&32 != 0 {
			start += int(b[4]) + 1
		}
		if start >= 188 {
			continue
		}
		payload := b[start:]
		cc := b[3] & 15
		if table.active && cc != (table.last+1)&15 {
			table.active = false
			table.data = nil
		}
		table.last = cc
		if b[1]&64 != 0 {
			pointer := int(payload[0])
			if pointer > len(payload)-1 {
				table.active = false
				continue
			}
			if table.active && pointer > 0 {
				table.data = append(table.data, payload[1:1+pointer]...)
				if videoSections(pid, table, tables) {
					return true
				}
			}
			table.data = nil
			table.active = true
			payload = payload[1+pointer:]
		}
		if table.active {
			table.data = append(table.data, payload...)
			if videoSections(pid, table, tables) {
				return true
			}
		}
	}
	return false
}
func videoSections(pid uint16, t *videoPSI, tables map[uint16]*videoPSI) bool {
	for len(t.data) >= 3 {
		b := t.data
		n := 3 + int(b[1]&15)*256 + int(b[2])
		if b[0] == 255 || n < 12 || n > 1024 || b[1]&0xf0 != 0xb0 {
			t.data = nil
			t.active = false
			break
		}
		if len(b) < n {
			break
		}
		t.data = b[n:]
		section := b[:n-4]
		if b[5]&1 == 0 {
			continue
		}
		if pid == 0 && b[0] == 0 && (len(section)-8)%4 == 0 {
			for i := 8; i+4 <= len(section); i += 4 {
				key := uint16(section[i+2]&31)<<8 | uint16(section[i+3])
				if vbe.Uint16(section[i:]) != 0 && tables[key] == nil && len(tables) < 256 {
					tables[key] = &videoPSI{}
				}
			}
		} else if pid != 0 && b[0] == 2 && len(section) >= 12 {
			i := 12 + int(section[10]&15)*256 + int(section[11])
			for i+5 <= len(section) {
				end := i + 5 + int(section[i+3]&15)*256 + int(section[i+4])
				if end > len(section) {
					break
				}
				switch section[i] {
				case 1, 2, 0x10, 0x1b, 0x20, 0x21, 0x24, 0x27, 0x33, 0x42, 0xd1, 0xea:
					return true
				}
				i = end
			}
		}
	}
	return false
}
