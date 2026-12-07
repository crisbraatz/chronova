package mediaformat

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
)

func TestDetectPhotoFormats(t *testing.T) {
	pixels := image.NewGray(image.Rect(0, 0, 2, 2))
	var jpegImage, pngImage, gifImage bytes.Buffer
	if err := jpeg.Encode(&jpegImage, pixels, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&pngImage, pixels); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifImage, pixels, nil); err != nil {
		t.Fatal(err)
	}
	jxlSignature := []byte("\x00\x00\x00\x0cJXL \x0d\x0a\x87\x0a")
	// Small dimensions (8 pixels high, square), default image metadata,
	// then bytes of frame data. Format sniffing does not decode the frame.
	jxlHeader := []byte{0xff, 0x0a, 0x41, 0x02, 0x00, 0x00}
	partialJXL := append(append([]byte{}, jxlSignature...), photoBoxFixture("jxlp", []byte{0, 0, 0, 0, 0xff})...)
	partialJXL = append(partialJXL, photoBoxFixture("jxlp", append([]byte{0x80, 0, 0, 1}, jxlHeader[1:]...))...)
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"JPEG", jpegImage.Bytes(), "JPEG"},
		{"PNG", pngImage.Bytes(), "PNG"},
		{"GIF", gifImage.Bytes(), "GIF"},
		{"WebP", webpPhotoFixture(), "WebP"},
		{"AVIF", isoPictureFixture("mif1", "avif"), "AVIF"},
		{"HEIC/HEIF", isoPictureFixture("heic", "mif1"), "HEIC/HEIF"},
		{"generic HEIF", isoPictureFixture("mif1"), "HEIC/HEIF"},
		{"HEIF sequence", append(photoFTYP("msf1", "hevc"), photoBoxFixture("moov", photoBoxFixture("trak", photoBoxFixture("mdia", photoHandlerFixture("pict"))))...), "HEIC/HEIF"},
		{"BMP", bmpPhotoFixture(), "BMP"},
		{"TIFF", tiffPhotoFixture(42, false, false), "TIFF"},
		{"BigTIFF", bigTIFFPhotoFixture(), "TIFF"},
		{"JPEG XL container", append(append([]byte{}, jxlSignature...), photoBoxFixture("jxlc", jxlHeader)...), "JPEG XL"},
		{"JPEG XL partial codestream", partialJXL, "JPEG XL"},
		{"DNG", tiffPhotoFixture(42, true, false), "DNG"},
		{"CR2", tiffPhotoFixture(42, false, true), "CR2"},
		{"CR3", canonRawFixture(), "CR3"},
		{"CR3 brand without raw track", append(photoFTYP("crx "), photoBoxFixture("moov", photoBoxFixture("trak", photoBoxFixture("mdia", photoHandlerFixture("soun"))))...), ""},
		{"RAF", rafPhotoFixture(), "RAF"},
		{"ORF", tiffPhotoFixture(0x4f52, false, false), "ORF"},
		{"ORF alternate byte order", []byte("MMOR\x00\x00\x00\x08\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00"), "ORF"},
		{"RW2", tiffPhotoFixture(0x55, false, false), "RW2"},
		{"plain text", []byte("This is not a photo"), ""},
		{"PNG signature only", pngImage.Bytes()[:8], ""},
		{"PNG header with truncated chunk", pngImage.Bytes()[:34], ""},
		{"GIF header with no image descriptor", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), ""},
		{"JPEG truncated marker", jpegImage.Bytes()[:4], ""},
		{"invalid TIFF directory offset", []byte("II\x2a\x00\xff\xff\xff\xffx"), ""},
		{"invalid JPEG XL signature-only container", jxlSignature, ""},
		{"JPEG XL signature-only codestream", []byte{0xff, 0x0a}, ""},
		{"JPEG XL signature with one arbitrary byte", []byte{0xff, 0x0a, 0}, ""},
		{"raw JPEG XL without a container", jxlHeader, ""},
		{"unrelated binary starting with the JPEG XL codestream prefix", append([]byte{0xff, 0x0a}, bytes.Repeat([]byte{0}, 62)...), ""},
		{"JPEG XL truncated codestream box", append(append([]byte{}, jxlSignature...), photoBoxFixture("jxlc", []byte{0xff, 0x0a, 0})...), ""},
		{"HEIC brand without picture", photoFTYP("heic", "mif1"), ""},
		{"audio-only shared container", append(photoFTYP("M4A ", "mif1"), photoBoxFixture("moov", photoBoxFixture("trak", photoBoxFixture("mdia", photoHandlerFixture("soun"))))...), ""},
		{"video with photo metadata and a generic primary brand", append(isoPictureFixture("isom", "mif1"), photoBoxFixture("moov", photoBoxFixture("trak", photoBoxFixture("mdia", photoHandlerFixture("vide"))))...), ""},
		{"video-only shared container", append(photoFTYP("isom", "mif1"), photoBoxFixture("moov", photoBoxFixture("trak", photoBoxFixture("mdia", photoHandlerFixture("vide"))))...), ""},
		{"oversized box", []byte("\xff\xff\xff\xffftypheic0000mif1"), ""},
		{"WAV", []byte("RIFF\x20\x00\x00\x00WAVEfmt "), ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := detectPhoto(bytes.NewReader(test.data), int64(len(test.data)))
			if err != nil || got != test.want {
				t.Fatalf("detectPhoto() = %q, %v; want %q, nil", got, err, test.want)
			}
		})
	}
}

func TestDetectPhotoReportsReadErrors(t *testing.T) {
	readError := errors.New("read failed")
	for _, test := range []struct {
		name  string
		input io.ReaderAt
		size  int64
		want  error
	}{
		{"actual read failed", failingPhotoReader{err: readError}, 32, readError},
		{"changed during read", bytes.NewReader([]byte("shortened")), 32, io.ErrUnexpectedEOF},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := detectPhoto(test.input, test.size); !errors.Is(err, test.want) {
				t.Fatalf("detectPhoto() error = %v; want %v", err, test.want)
			}
		})
	}
}

type failingPhotoReader struct {
	err error
}

func (reader failingPhotoReader) ReadAt([]byte, int64) (int, error) {
	return 0, reader.err
}

func photoBoxFixture(kind string, payload []byte) []byte {
	box := make([]byte, 8, 8+len(payload))
	binary.BigEndian.PutUint32(box[:4], uint32(8+len(payload)))
	copy(box[4:], kind)
	return append(box, payload...)
}

func photoFTYP(major string, compatibility ...string) []byte {
	payload := append([]byte(major), 0, 0, 0, 0)
	for _, brand := range compatibility {
		payload = append(payload, brand...)
	}
	return photoBoxFixture("ftyp", payload)
}

func photoHandlerFixture(kind string) []byte {
	return photoBoxFixture("hdlr", append(make([]byte, 8), kind...))
}

func isoPictureFixture(major string, compatibility ...string) []byte {
	payload := append(make([]byte, 4), photoHandlerFixture("pict")...)
	payload = append(payload, photoBoxFixture("pitm", []byte{0, 0, 0, 0, 0, 1})...)
	return append(photoFTYP(major, compatibility...), photoBoxFixture("meta", payload)...)
}

func canonRawFixture() []byte {
	entry := photoBoxFixture("CRAW", make([]byte, 78))
	payload := append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, entry...)
	for _, name := range []string{"stsd", "stbl", "minf", "mdia", "trak", "moov"} {
		payload = photoBoxFixture(name, payload)
	}
	return append(photoFTYP("crx "), payload...)
}

func bmpPhotoFixture() []byte {
	image := make([]byte, 58)
	copy(image, "BM")
	binary.LittleEndian.PutUint32(image[2:6], uint32(len(image)))
	binary.LittleEndian.PutUint32(image[10:14], 54)
	binary.LittleEndian.PutUint32(image[14:18], 40)
	binary.LittleEndian.PutUint32(image[18:22], 1)
	binary.LittleEndian.PutUint32(image[22:26], 1)
	binary.LittleEndian.PutUint16(image[26:28], 1)
	binary.LittleEndian.PutUint16(image[28:30], 24)
	return image
}

func webpPhotoFixture() []byte {
	return []byte("RIFF\x12\x00\x00\x00WEBPVP8L\x05\x00\x00\x00\x2f\x00\x00\x00\x00\x00")
}

func rafPhotoFixture() []byte {
	image := make([]byte, 115)
	copy(image, "FUJIFILMCCD-RAW ")
	binary.BigEndian.PutUint32(image[84:88], 112)
	binary.BigEndian.PutUint32(image[88:92], 3)
	copy(image[112:], "\xff\xd8\xff")
	return image
}

func tiffPhotoFixture(magic uint16, dng, cr2 bool) []byte {
	offset := 8
	if cr2 {
		offset = 16
	}
	count := 2
	if dng {
		count++
	}
	header := make([]byte, offset+2+count*12+4)
	copy(header, "II")
	binary.LittleEndian.PutUint16(header[2:4], magic)
	binary.LittleEndian.PutUint32(header[4:8], uint32(offset))
	if cr2 {
		copy(header[8:12], "CR\x02\x00")
	}
	binary.LittleEndian.PutUint16(header[offset:], uint16(count))
	for index, tag := range []uint16{256, 257} {
		entry := header[offset+2+index*12:]
		binary.LittleEndian.PutUint16(entry, tag)
		binary.LittleEndian.PutUint16(entry[2:], 3)
		binary.LittleEndian.PutUint32(entry[4:], 1)
		binary.LittleEndian.PutUint16(entry[8:], 2)
	}
	if dng {
		entry := header[offset+26:]
		binary.LittleEndian.PutUint16(entry, 50706)
		binary.LittleEndian.PutUint16(entry[2:], 1)
		binary.LittleEndian.PutUint32(entry[4:], 4)
		copy(entry[8:], "\x01\x04\x00\x00")
	}
	return header
}

func bigTIFFPhotoFixture() []byte {
	header := make([]byte, 72)
	copy(header, "MM\x00\x2b\x00\x08\x00\x00")
	binary.BigEndian.PutUint64(header[8:], 16)
	binary.BigEndian.PutUint64(header[16:], 2)
	for index, tag := range []uint16{256, 257} {
		entry := header[24+index*20:]
		binary.BigEndian.PutUint16(entry, tag)
		binary.BigEndian.PutUint16(entry[2:], 16)
		binary.BigEndian.PutUint64(entry[4:], 1)
		binary.BigEndian.PutUint64(entry[12:], 2)
	}
	return header
}

func FuzzDetectPhoto(f *testing.F) {
	f.Add(isoPictureFixture("heic", "mif1"))
	f.Add(canonRawFixture())
	f.Add(webpPhotoFixture())
	f.Add(tiffPhotoFixture(42, true, false))
	f.Fuzz(func(t *testing.T, content []byte) {
		_, err := detectPhoto(bytes.NewReader(content), int64(len(content)))
		if err != nil {
			t.Fatalf("in-memory content produced an I/O error: %v", err)
		}
	})
}
