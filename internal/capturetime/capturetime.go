// Package capturetime reads dates used to order recognized media.
package capturetime

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

// Read prefers an embedded capture date and uses native file creation time as a
// fallback. It returns a zero time when neither is available. Invalid or absent
// metadata is ignored. Read failures are returned to the caller.
func Read(file *os.File, info fs.FileInfo, format mediaformat.Format) (time.Time, error) {
	embedded, err := embeddedTime(metadataSource{reader: file, length: info.Size()}, format.Name)
	if err != nil || !embedded.IsZero() {
		return embedded, err
	}
	return creationTime(file, info)
}

type metadataSource struct {
	reader io.ReaderAt
	start  int64
	length int64
}

func (source metadataSource) slice(offset, length int64) (metadataSource, bool) {
	if offset < 0 || length < 0 || offset > source.length || length > source.length-offset {
		return metadataSource{}, false
	}
	return metadataSource{reader: source.reader, start: source.start + offset, length: length}, true
}

// Records outside the file's observed size are malformed metadata. A short read
// inside that size means the file could not be read as inspected by the caller.
func (source metadataSource) read(offset int64, count int) ([]byte, error) {
	if _, ok := source.slice(offset, int64(count)); !ok {
		return nil, nil
	}
	data := make([]byte, count)
	read, err := source.reader.ReadAt(data, source.start+offset)
	if read == count && (err == nil || errors.Is(err, io.EOF)) {
		return data, nil
	}
	if err == nil || errors.Is(err, io.EOF) {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, err
}

func embeddedTime(source metadataSource, format string) (time.Time, error) {
	switch format {
	case "JPEG":
		return jpegTime(source)
	case "TIFF", "DNG", "CR2", "ORF", "RW2":
		return exifTime(source)
	case "PNG":
		return pngTime(source)
	case "WebP":
		return webpTime(source)
	case "RAF":
		return rafTime(source)
	case "MP4", "MOV", "M4V", "3GP":
		return movieTime(source)
	case "JPEG XL", "CR3", "AVIF", "HEIC/HEIF":
		return isoPhotoTime(source, format)
	default:
		return time.Time{}, nil
	}
}
