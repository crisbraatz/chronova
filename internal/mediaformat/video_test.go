package mediaformat

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func vjoin(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
func vbox(id string, p []byte) []byte {
	return vjoin(vbe.AppendUint32(nil, uint32(len(p)+8)), []byte(id), p)
}
func vmp4(brand, handler string) []byte {
	h := make([]byte, 24)
	copy(h[8:], handler)
	return vjoin(vbox("ftyp", vjoin([]byte(brand), make([]byte, 4))), vbox("moov", vbox("trak", vbox("mdia", vbox("hdlr", h)))))
}
func vriff(id string, p []byte) []byte {
	return vjoin([]byte(id), vle.AppendUint32(nil, uint32(len(p))), p, make([]byte, len(p)%2))
}
func vavi(track string) []byte {
	h := make([]byte, 56)
	copy(h, track)
	return vriff("RIFF", vjoin([]byte("AVI "), vriff("LIST", vjoin([]byte("hdrl"), vriff("LIST", vjoin([]byte("strl"), vriff("strh", h)))))))
}
func velem(id, p []byte) []byte { return vjoin(id, []byte{128 | byte(len(p))}, p) }
func vmkv(doc string, typ byte) []byte {
	return vjoin(velem([]byte{0x1a, 0x45, 0xdf, 0xa3}, velem([]byte{0x42, 0x82}, []byte(doc))),
		velem([]byte{0x18, 0x53, 0x80, 0x67}, velem([]byte{0x16, 0x54, 0xae, 0x6b}, velem([]byte{0xae}, velem([]byte{0x83}, []byte{typ})))))
}
func vasf(video bool) []byte {
	p := make([]byte, 54)
	if video {
		copy(p, asfVideo)
	}
	child := vjoin(asfStream, vle.AppendUint64(nil, 78), p)
	return vjoin(asfHeader, vle.AppendUint64(nil, 108), []byte{1, 0, 0, 0, 1, 2}, child)
}
func vflv(typ byte) []byte {
	return vjoin([]byte{'F', 'L', 'V', 1, 5, 0, 0, 0, 9, 0, 0, 0, 0, typ, 0, 0, 5, 0, 0, 0, 0, 0, 0, 0, 0x17, 1, 0, 0, 0}, vbe.AppendUint32(nil, 16))
}
func vpkt(pid byte, data []byte, wide bool) []byte {
	p := bytes.Repeat([]byte{255}, 188)
	copy(p, []byte{0x47, 0x40, pid, 0x10, 0})
	copy(p[5:], data)
	if wide {
		return vjoin(make([]byte, 4), p)
	}
	return p
}
func vts(typ byte, wide bool) []byte {
	pat := []byte{0, 0xb0, 13, 0, 1, 0xc1, 0, 0, 0, 1, 0xe0, 42, 0, 0, 0, 0}
	pmt := []byte{2, 0xb0, 18, 0, 1, 0xc1, 0, 0, 0xe0, 43, 0xf0, 0, typ, 0xe0, 43, 0xf0, 0, 0, 0, 0, 0}
	return vjoin(vpkt(0, pat, wide), vpkt(42, pmt, wide))
}
func TestVideoContainers(t *testing.T) {
	cases := []struct {
		name string
		b    []byte
		want string
	}{
		{"mp4", vmp4("isom", "vide"), "MP4"}, {"mov", vmp4("qt  ", "vide"), "MOV"}, {"m4v", vmp4("M4V ", "vide"), "M4V"}, {"3gp", vmp4("3gp6", "vide"), "3GP"},
		{"audio mp4", vmp4("isom", "soun"), ""}, {"avi", vavi("vids"), "AVI"}, {"wave track", vavi("auds"), ""},
		{"mkv", vmkv("matroska", 1), "MKV"}, {"webm", vmkv("webm", 1), "WebM"}, {"audio webm", vmkv("webm", 2), ""},
		{"wmv", vasf(true), "WMV"}, {"asf without video", vasf(false), ""}, {"flv", vflv(9), "FLV"}, {"flv audio", vflv(8), ""},
		{"ts", vts(0x1b, false), "MPEG-TS"}, {"m2ts", vts(0x24, true), "MPEG-TS"}, {"audio ts", vts(0x0f, false), ""},
		{"text", []byte("example: vide, moov, mp42, FLV"), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, e := detectVideo(bytes.NewReader(c.b), int64(len(c.b)))
			if e != nil || got != c.want {
				t.Fatalf("got %q, %v; want %q", got, e, c.want)
			}
			if c.want != "" {
				b := c.b[:len(c.b)-1]
				got, e = detectVideo(bytes.NewReader(b), int64(len(b)))
				if e != nil || got != "" {
					t.Fatalf("truncated: %q, %v", got, e)
				}
			}
		})
	}
}

type videoFail struct{ err error }

func (r videoFail) ReadAt([]byte, int64) (int, error) { return 0, r.err }
func TestVideoReads(t *testing.T) {
	errRead := errors.New("storage unavailable")
	for _, e := range []error{errRead, io.EOF, io.ErrUnexpectedEOF} {
		got, err := detectVideo(videoFail{e}, 512)
		if got != "" || (e == errRead && !errors.Is(err, e)) || (e != errRead && err != nil) {
			t.Fatalf("read %v: %q, %v", e, got, err)
		}
	}
}

// Simulate a multi-gigabyte media payload followed by the track metadata.
// Reading any payload bytes fails the test, independent of available memory.
type videoSparse struct {
	header, tail []byte
	tailOffset   int64
}

func (r videoSparse) ReadAt(dst []byte, off int64) (int, error) {
	if off >= r.tailOffset {
		return bytes.NewReader(r.tail).ReadAt(dst, off-r.tailOffset)
	}
	return bytes.NewReader(r.header).ReadAt(dst, off)
}
func TestVideoSkipsLargeMediaPayload(t *testing.T) {
	file := vmp4("isom", "vide")
	const mdatSize = uint64(1) << 34
	header := vjoin(file[:16], []byte{0, 0, 0, 1, 'm', 'd', 'a', 't'}, vbe.AppendUint64(nil, mdatSize))
	r := videoSparse{header: header, tail: file[16:], tailOffset: int64(mdatSize) + 16}
	got, err := detectVideo(r, r.tailOffset+int64(len(r.tail)))
	if err != nil || got != "MP4" {
		t.Fatalf("%q, %v", got, err)
	}
}
func TestMissingVideoMetadata(t *testing.T) {
	boxes := vmp4("isom", "vide")
	copy(boxes[20:24], "mdat")
	invalidBox := vmp4("qt  ", "vide")
	copy(invalidBox[16:], []byte{0xff, 0xff, 0xff, 0xff})
	for _, b := range [][]byte{boxes, invalidBox, vmkv("document", 1), vflv(18), vbox("wide", []byte("videvide")), vpkt(0, []byte("vide"), false)} {
		got, err := detectVideo(bytes.NewReader(b), int64(len(b)))
		if err != nil || got != "" {
			t.Fatalf("%q, %v", got, err)
		}
	}
}
