package mediaformat

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
)

// Metadata walks skip payloads and cap work even for hostile input.
type videoProbe struct {
	src   io.ReaderAt
	size  int64
	reads int
	err   error
}

func (p *videoProbe) get(off int64, n int, end int64) []byte {
	if p.err != nil || off < 0 || end > p.size || off > end || int64(n) > end-off || n < 0 || p.reads >= 16000 {
		return nil
	}
	p.reads++
	b := make([]byte, n)
	count, e := p.src.ReadAt(b, off)
	if e != nil && !errors.Is(e, io.EOF) && !errors.Is(e, io.ErrUnexpectedEOF) {
		p.err = e
		return nil
	}
	if count != n {
		return nil
	}
	return b
}

var vbe = binary.BigEndian
var vle = binary.LittleEndian

func detectVideo(source io.ReaderAt, size int64) (string, error) {
	p := videoProbe{src: source, size: size}
	h := p.get(0, 12, size)
	if h == nil {
		return "", p.err
	}
	var name string
	switch {
	case string(h[:4]) == "RIFF" && string(h[8:]) == "AVI ":
		end := int64(vle.Uint32(h[4:])) + 8
		if end <= size && p.avi(12, end, 0) {
			name = "AVI"
		}
	case bytes.Equal(h[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}):
		name = p.matroska()
	case string(h[:3]) == "FLV" && h[3] == 1 && h[4]&1 != 0:
		if p.flv(int64(vbe.Uint32(h[5:]))) {
			name = "FLV"
		}
	case bytes.Equal(h[:4], asfHeader[:4]):
		if p.asf() {
			name = "WMV"
		}
	case h[0] == 0x47 || h[4] == 0x47:
		if p.transport() {
			name = "MPEG-TS"
		}
	default:
		switch string(h[4:8]) {
		case "ftyp", "moov", "mdat", "wide", "free", "skip":
			name = p.iso()
		}
	}
	return name, p.err
}
func (p *videoProbe) avi(pos, end int64, level int) bool {
	for pos < end {
		h := p.get(pos, 8, end)
		if h == nil {
			return false
		}
		n := int64(vle.Uint32(h[4:]))
		start := pos + 8
		if n+(n&1) > end-start {
			return false
		}
		if string(h[:4]) == "LIST" && level < 2 {
			typ := p.get(start, 4, start+n)
			if (level == 0 && string(typ) == "hdrl" || level == 1 && string(typ) == "strl") && p.avi(start+4, start+n, level+1) {
				return true
			}
		}
		if level == 2 && string(h[:4]) == "strh" && n >= 56 {
			t := string(p.get(start, 4, start+n))
			if t == "vids" || t == "iavs" {
				return true
			}
		}
		pos = start + n + (n & 1)
	}
	return false
}

type videoBox struct {
	kind       string
	start, end int64
}

func (p *videoProbe) box(pos, end int64) (videoBox, bool) {
	h := p.get(pos, 8, end)
	if h == nil {
		return videoBox{}, false
	}
	n := uint64(vbe.Uint32(h))
	header := int64(8)
	if n == 1 {
		b := p.get(pos+8, 8, end)
		if b == nil {
			return videoBox{}, false
		}
		n = vbe.Uint64(b)
		header = 16
	} else if n == 0 {
		n = uint64(end - pos)
	}
	if n < uint64(header) || n > uint64(end-pos) {
		return videoBox{}, false
	}
	return videoBox{string(h[4:]), pos + header, pos + int64(n)}, true
}
func (p *videoProbe) isoTrack(pos, end int64, level int) bool {
	keys := [...]string{"trak", "mdia", "hdlr"}
	for pos < end {
		b, ok := p.box(pos, end)
		if !ok {
			return false
		}
		if b.kind == keys[level] {
			if level == 2 {
				h := p.get(b.start, 24, b.end)
				if h != nil && string(h[8:12]) == "vide" {
					return true
				}
			} else if p.isoTrack(b.start, b.end, level+1) {
				return true
			}
		}
		pos = b.end
	}
	return false
}
func videoBrand(s string) string {
	switch s {
	case "qt  ":
		return "MOV"
	case "M4V ", "M4VH", "M4VP":
		return "M4V"
	case "isom", "mp41", "mp42", "avc1", "dash", "MSNV", "F4V ", "iso2", "iso3", "iso4", "iso5", "iso6", "iso7", "iso8", "iso9":
		return "MP4"
	}
	if strings.HasPrefix(s, "3gp") || strings.HasPrefix(s, "3gr") || strings.HasPrefix(s, "3gs") || strings.HasPrefix(s, "3ge") {
		return "3GP"
	}
	return ""
}
func (p *videoProbe) iso() string {
	name := "MOV"
	video := false
	for pos := int64(0); pos < p.size; {
		b, ok := p.box(pos, p.size)
		if !ok {
			return ""
		}
		switch b.kind {
		case "ftyp":
			if b.end-b.start < 8 || (b.end-b.start)%4 != 0 {
				return ""
			}
			name = videoBrand(string(p.get(b.start, 4, b.end)))
			if name == "" {
				return ""
			}
		case "moov":
			video = video || p.isoTrack(b.start, b.end, 0)
		}
		pos = b.end
	}
	if video {
		return name
	}
	return ""
}

var asfHeader = []byte{0x30, 0x26, 0xb2, 0x75, 0x8e, 0x66, 0xcf, 0x11, 0xa6, 0xd9, 0, 0xaa, 0, 0x62, 0xce, 0x6c}
var asfStream = []byte{0x91, 7, 0xdc, 0xb7, 0xb7, 0xa9, 0xcf, 0x11, 0x8e, 0xe6, 0, 0xc0, 0x0c, 0x20, 0x53, 0x65}
var asfVideo = []byte{0xc0, 0xef, 0x19, 0xbc, 0x4d, 0x5b, 0xcf, 0x11, 0xa8, 0xfd, 0, 0x80, 0x5f, 0x5c, 0x44, 0x2b}

func (p *videoProbe) asf() bool {
	h := p.get(0, 30, p.size)
	if h == nil || !bytes.Equal(h[:16], asfHeader) || h[28] != 1 || h[29] != 2 {
		return false
	}
	total := vle.Uint64(h[16:])
	if total > uint64(p.size) || total < 30 {
		return false
	}
	pos := int64(30)
	for i := vle.Uint32(h[24:]); i > 0; i-- {
		o := p.get(pos, 24, int64(total))
		if o == nil {
			return false
		}
		n := vle.Uint64(o[16:])
		if n < 24 || n > total-uint64(pos) {
			return false
		}
		if bytes.Equal(o[:16], asfStream) && n >= 78 && bytes.Equal(p.get(pos+24, 16, pos+int64(n)), asfVideo) {
			return true
		}
		pos += int64(n)
	}
	return false
}
func (p *videoProbe) flv(pos int64) bool {
	if pos < 9 {
		return false
	}
	z := p.get(pos, 4, p.size)
	if z == nil || vbe.Uint32(z) != 0 {
		return false
	}
	pos += 4
	for pos < p.size {
		h := p.get(pos, 11, p.size)
		if h == nil {
			return false
		}
		n := int64(h[1])<<16 | int64(h[2])<<8 | int64(h[3])
		start := pos + 11
		if n > p.size-start {
			return false
		}
		trailer := p.get(start+n, 4, p.size)
		if trailer == nil || int64(vbe.Uint32(trailer)) != 11+n {
			return false
		}
		if h[0] == 9 && n >= 2 {
			v := p.get(start, 1, start+n)
			if v == nil {
				return false
			}
			frame := (v[0] >> 4) & 7
			codec := v[0] & 15
			if frame > 0 && frame < 5 {
				if v[0]&0x80 == 0 && codec >= 1 && codec <= 7 {
					return true
				}
				if v[0]&0x80 != 0 {
					switch string(p.get(start+1, 4, start+n)) {
					case "av01", "hvc1", "vp09", "avc1":
						return true
					}
				}
			}
		}
		pos = start + n + 4
	}
	return false
}
