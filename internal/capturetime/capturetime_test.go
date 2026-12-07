package capturetime

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

func TestEmbeddedCaptureDates(t *testing.T) {
	exif := exifFixture("2023:02:03 04:05:06", "+02:30", "125")
	expected := time.Date(2023, 2, 3, 1, 35, 6, 125000000, time.UTC)
	photoItems := heifFixture(exif)
	tests := []struct {
		format string
		data   []byte
	}{
		{"JPEG", jpegExifFixture(exif)},
		{"TIFF", exif},
		{"DNG", exif},
		{"PNG", append([]byte("\x89PNG\r\n\x1a\n"), pngChunk("eXIf", exif)...)},
		{"WebP", webpExifFixture(exif)},
		{"RAF", rafExifFixture(exif)},
		{"JPEG XL", box("Exif", append([]byte{0, 0, 0, 6, 'E', 'x', 'i', 'f', 0, 0}, exif...))},
		{"CR3", box("moov", box("uuid", append(make([]byte, 16), box("CMT2", exif)...)))},
		{"HEIC/HEIF", photoItems},
		{"AVIF", photoItems},
	}
	for _, test := range tests {
		t.Run(test.format, func(t *testing.T) {
			actual, err := embeddedTime(testSource(test.data), test.format)
			if err != nil || !actual.Equal(expected) {
				t.Fatalf("embeddedTime() = %s, %v; want %s, nil", actual, err, expected)
			}
		})
	}
}

func TestReadPrefersEmbeddedDateToBirthTime(t *testing.T) {
	content := jpegExifFixture(exifFixture("2019:01:02 03:04:05", "", ""))
	expected := time.Date(2019, 1, 2, 3, 4, 5, 0, time.UTC)
	name := filepath.Join(t.TempDir(), "photo")
	if err := os.WriteFile(name, content, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	birth, err := creationTime(file, info)
	if err != nil {
		t.Fatal(err)
	}
	if expected.Equal(birth) {
		t.Fatal("fixture birth time unexpectedly matches embedded date")
	}

	actual, err := Read(file, info, mediaformat.Format{Kind: mediaformat.Photo, Name: "JPEG"})
	if err != nil || !actual.Equal(expected) {
		t.Fatalf("Read() = %s, %v; want %s, nil", actual, err, expected)
	}
}

func TestReadFallsBackToCreationOnly(t *testing.T) {
	name := filepath.Join(t.TempDir(), "undated")
	if err := os.WriteFile(name, []byte("no capture metadata"), 0o600); err != nil {
		t.Fatal(err)
	}
	modTime := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(name, modTime, modTime); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	birth, err := creationTime(file, info)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := Read(file, info, mediaformat.Format{Kind: mediaformat.Photo, Name: "JPEG"})
	if err != nil || !actual.Equal(birth) || actual.Equal(modTime) {
		t.Fatalf("Read() = %s, %v; want native birth time %s, distinct from the mod time", actual, err, birth)
	}
}

func TestMovieCaptureDateTakesPrecedence(t *testing.T) {
	creation := time.Date(2023, 7, 2, 19, 0, 0, 0, time.UTC)
	expected := time.Date(2021, 6, 2, 12, 15, 45, 75_000_000, time.UTC)
	for _, format := range []string{"MP4", "MOV", "M4V", "3GP"} {
		t.Run(format, func(t *testing.T) {
			file := box("moov", append(movieFixtureHeader(creation, 0), quickTimeMeta("2021-06-02T08:15:45.075-0400")...))
			actual, err := embeddedTime(testSource(file), format)
			if err != nil || !actual.Equal(expected) {
				t.Fatalf("embeddedTime() = %s, %v; want %s, nil", actual, err, expected)
			}
		})
	}

	future := time.Date(2102, 2, 2, 4, 0, 0, 0, time.UTC)
	file := box("moov", append(movieFixtureHeader(future, 1), quickTimeMeta("unknown")...))
	actual, err := embeddedTime(testSource(file), "MOV")
	if err != nil || !actual.Equal(future) {
		t.Fatalf("v1 movie fallback = %s, %v; want %s, nil", actual, err, future)
	}
}

func TestInvalidEmbeddedMetadataDoesNotInventDates(t *testing.T) {
	exif := exifFixture("2023:13:03 04:05:06", "", "")
	truncated := exifFixture("2023:02:03 04:05:06", "", "")[:49]
	tests := []struct {
		format  string
		content []byte
	}{
		{"TIFF", exif},
		{"TIFF", truncated},
		{"JPEG", jpegExifFixture(truncated)},
		{"PNG", []byte("\x89PNG\r\n\x1a\n\xff\xff\xff\xffeXIf")},
		{"MOV", box("moov", movieFixtureHeader(time.Unix(-2082844800, 0), 0))},
		{"MOV", append([]byte{0xff, 0xff, 0xff, 0xff}, []byte("moov")...)},
	}
	for _, test := range tests {
		actual, err := embeddedTime(testSource(test.content), test.format)
		if err != nil || !actual.IsZero() {
			t.Errorf("%s malformed metadata = %s, %v; want zero, nil", test.format, actual, err)
		}
	}
}

func TestReadPropagatesUnderlyingErrors(t *testing.T) {
	name := filepath.Join(t.TempDir(), "modified")
	data := jpegExifFixture(exifFixture("2019:01:02 03:04:05", "", ""))
	if err := os.WriteFile(name, data, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Truncate(name, 1); err != nil {
		t.Fatal(err)
	}
	_, err = Read(file, info, mediaformat.Format{Kind: mediaformat.Photo, Name: "JPEG"})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Read() error = %v; want %v", err, io.ErrUnexpectedEOF)
	}
}

func testSource(contents []byte) metadataSource {
	return metadataSource{reader: bytes.NewReader(contents), length: int64(len(contents))}
}

func exifFixture(date, zone, fraction string) []byte {
	order := binary.LittleEndian
	data := make([]byte, 26+2+36+4)
	copy(data, "II\x2a\x00")
	order.PutUint32(data[4:], 8)
	order.PutUint16(data[8:], 1)
	order.PutUint16(data[10:], 34665)
	order.PutUint16(data[12:], 4)
	order.PutUint32(data[14:], 1)
	order.PutUint32(data[18:], 26)
	order.PutUint16(data[26:], 3)
	values := []struct {
		tag  uint16
		text string
	}{
		{36867, date},
		{36881, zone},
		{37521, fraction},
	}
	for index, value := range values {
		entry := data[28+12*index:]
		order.PutUint16(entry, value.tag)
		order.PutUint16(entry[2:], 2)
		length := len(value.text) + 1
		order.PutUint32(entry[4:], uint32(length))
		if length <= 4 {
			copy(entry[8:12], value.text)
			continue
		}
		order.PutUint32(entry[8:12], uint32(len(data)))
		data = append(data, value.text...)
		data = append(data, 0)
	}
	return data
}

func jpegExifFixture(exif []byte) []byte {
	data := []byte{0xff, 0xd8, 0xff, 0xe1, 0, 0}
	binary.BigEndian.PutUint16(data[4:], uint16(len(exif)+8))
	data = append(data, "Exif\x00\x00"...)
	return append(append(data, exif...), 0xff, 0xd9)
}

func pngChunk(kind string, data []byte) []byte {
	chunk := make([]byte, 8)
	binary.BigEndian.PutUint32(chunk, uint32(len(data)))
	copy(chunk[4:], kind)
	chunk = append(chunk, data...)
	return binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
}

func webpExifFixture(exif []byte) []byte {
	header := append([]byte("RIFF\x00\x00\x00\x00WEBPEXIF"), make([]byte, 4)...)
	binary.LittleEndian.PutUint32(header[16:], uint32(len(exif)))
	data := append(header, exif...)
	if len(exif)%2 != 0 {
		data = append(data, 0)
	}
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	return data
}

func rafExifFixture(exif []byte) []byte {
	header := make([]byte, 112)
	copy(header, "FUJIFILMCCD-RAW ")
	preview := jpegExifFixture(exif)
	binary.BigEndian.PutUint32(header[84:], uint32(len(header)))
	binary.BigEndian.PutUint32(header[88:], uint32(len(preview)))
	return append(header, preview...)
}

func box(kind string, payload []byte) []byte {
	header := make([]byte, 8)
	binary.BigEndian.PutUint32(header, uint32(8+len(payload)))
	copy(header[4:], kind)
	return append(header, payload...)
}

func heifFixture(exif []byte) []byte {
	id := uint16(1)
	item := []byte{2, 0, 0, 0, 0, 0, 0, 0, 'E', 'x', 'i', 'f'}
	binary.BigEndian.PutUint16(item[4:], id)
	items := box("iinf", append([]byte{0, 0, 0, 0, 0, 1}, box("infe", item)...))
	embedded := box("idat", append([]byte{0, 0, 0, 0}, exif...))
	location := []byte{1, 0, 0, 0, 0x44, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1}
	binary.BigEndian.PutUint16(location[8:], id)
	location = binary.BigEndian.AppendUint32(location, 0)
	location = binary.BigEndian.AppendUint32(location, uint32(len(embedded)-8))
	meta := append([]byte{0, 0, 0, 0}, items...)
	meta = append(meta, box("iloc", location)...)
	return box("meta", append(meta, embedded...))
}

func movieFixtureHeader(created time.Time, version byte) []byte {
	payload := []byte{version, 0, 0, 0}
	epochSeconds := uint64(created.Unix() + 2082844800)
	if version == 0 {
		payload = binary.BigEndian.AppendUint32(payload, uint32(epochSeconds))
	} else {
		payload = binary.BigEndian.AppendUint64(payload, epochSeconds)
	}
	return box("mvhd", payload)
}

func quickTimeMeta(date string) []byte {
	keys := box("keys", append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, box("mdta", []byte("com.apple.quicktime.creationdate"))...))
	value := append([]byte{0, 0, 0, 1, 0, 0, 0, 0}, date...)
	items := box("ilst", box("\x00\x00\x00\x01", box("data", value)))
	meta := append([]byte{0, 0, 0, 0}, keys...)
	return box("udta", box("meta", append(meta, items...)))
}
