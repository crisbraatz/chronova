package mediaformat

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

type photoInput struct {
	reader io.ReaderAt
	size   int64
}

func detectPhoto(source io.ReaderAt, size int64) (string, error) {
	input := photoInput{reader: source, size: size}
	header, err := input.read(0, int(min(size, 32)))
	if err != nil {
		return "", err
	}

	switch {
	case bytes.HasPrefix(header, []byte{0xff, 0xd8, 0xff}):
		return photoMatch("JPEG", input.jpeg)
	case bytes.HasPrefix(header, []byte("\x89PNG\r\n\x1a\n")):
		return photoMatch("PNG", input.png)
	case bytes.HasPrefix(header, []byte("GIF87a")), bytes.HasPrefix(header, []byte("GIF89a")):
		return photoMatch("GIF", func() (bool, error) { return input.gif(header) })
	case photoHeaderAt(header, 0, "RIFF") && photoHeaderAt(header, 8, "WEBP"):
		return photoMatch("WebP", input.webp)
	case photoHeaderAt(header, 0, "BM"):
		return photoMatch("BMP", input.bmp)
	case photoHeaderAt(header, 0, "II"), photoHeaderAt(header, 0, "MM"):
		return input.tiff(header)
	case bytes.HasPrefix(header, []byte("\x00\x00\x00\x0cJXL \x0d\x0a\x87\x0a")):
		return photoMatch("JPEG XL", input.jpegXLContainer)
	case photoHeaderAt(header, 0, "FUJIFILMCCD-RAW "):
		return photoMatch("RAF", input.raf)
	case photoHeaderAt(header, 4, "ftyp"):
		return input.isoPhoto()
	default:
		return "", nil
	}
}

func photoMatch(name string, detect func() (bool, error)) (string, error) {
	found, err := detect()
	if !found || err != nil {
		return "", err
	}
	return name, nil
}

func (input photoInput) read(offset int64, length int) ([]byte, error) {
	if offset < 0 || length < 0 || offset > input.size || int64(length) > input.size-offset {
		return nil, nil
	}
	data := make([]byte, length)
	count, err := input.reader.ReadAt(data, offset)
	if count == length && (err == nil || errors.Is(err, io.EOF)) {
		return data, nil
	}
	if err == nil || errors.Is(err, io.EOF) {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, err
}

func photoHeaderAt(data []byte, offset int, signature string) bool {
	return offset <= len(data) && bytes.HasPrefix(data[offset:], []byte(signature))
}

func (input photoInput) jpeg() (bool, error) {
	offset := int64(2)
	for range 4096 {
		marker, err := input.read(offset, 2)
		if err != nil || marker == nil {
			return false, err
		}
		if marker[0] != 0xff {
			return false, nil
		}
		code := marker[1]
		if code == 0xff {
			offset++
			continue
		}
		if code < 0xc0 || code == 0xd8 || code == 0xd9 || code == 0xda || code >= 0xd0 && code <= 0xd7 {
			return false, nil
		}
		lengthBytes, err := input.read(offset+2, 2)
		if err != nil || lengthBytes == nil {
			return false, err
		}
		length := int64(binary.BigEndian.Uint16(lengthBytes))
		if length < 2 || length > input.size-offset-2 {
			return false, nil
		}
		switch code {
		case 0xc0, 0xc1, 0xc2, 0xc3, 0xc5, 0xc6, 0xc7, 0xc9, 0xca, 0xcb, 0xcd, 0xce, 0xcf:
			if length < 11 || offset+2+length == input.size {
				return false, nil
			}
			frame, err := input.read(offset+4, 6)
			if err != nil {
				return false, err
			}
			components := int64(frame[5])
			return components > 0 && length == 8+3*components &&
				binary.BigEndian.Uint16(frame[1:3]) > 0 && binary.BigEndian.Uint16(frame[3:5]) > 0, nil
		}
		offset += 2 + length
	}
	return false, nil
}

func (input photoInput) png() (bool, error) {
	header, err := input.read(8, 25)
	if err != nil || header == nil {
		return false, err
	}
	if binary.BigEndian.Uint32(header) != 13 || !photoHeaderAt(header, 4, "IHDR") {
		return false, nil
	}
	width, height := binary.BigEndian.Uint32(header[8:12]), binary.BigEndian.Uint32(header[12:16])
	if width == 0 || width >= 1<<31 || height == 0 || height >= 1<<31 ||
		header[18] != 0 || header[19] != 0 || header[20] > 1 ||
		crc32.ChecksumIEEE(header[4:21]) != binary.BigEndian.Uint32(header[21:25]) {
		return false, nil
	}
	for offset, chunks := int64(33), 0; chunks < 4096; chunks++ {
		chunk, err := input.read(offset, 8)
		if err != nil || chunk == nil {
			return false, err
		}
		length := int64(binary.BigEndian.Uint32(chunk))
		if length >= 1<<31 || length > input.size-offset-12 {
			return false, nil
		}
		switch string(chunk[4:8]) {
		case "IDAT":
			if length > 0 {
				return true, nil
			}
		case "IEND":
			return false, nil
		}
		offset += 12 + length
	}
	return false, nil
}

func (input photoInput) gif(header []byte) (bool, error) {
	if len(header) < 13 || binary.LittleEndian.Uint16(header[6:8]) == 0 || binary.LittleEndian.Uint16(header[8:10]) == 0 {
		return false, nil
	}

	offset := 13 + gifPaletteSize(header[10])
	readingExtension := false
	for range 4096 {
		block, err := input.read(offset, 1)
		if err != nil || block == nil {
			return false, err
		}
		if readingExtension {
			readingExtension = block[0] != 0
			offset += 1 + int64(block[0])
			continue
		}
		switch block[0] {
		case 0x21:
			readingExtension = true
			offset += 2
		case 0x2c:
			return input.gifImage(offset)
		default:
			return false, nil
		}
	}
	return false, nil
}

func gifPaletteSize(flags byte) int64 {
	if flags&0x80 != 0 {
		return 3 << ((flags & 7) + 1)
	}
	return 0
}

func (input photoInput) gifImage(offset int64) (bool, error) {
	descriptor, err := input.read(offset, 10)
	if err != nil || descriptor == nil {
		return false, err
	}
	if binary.LittleEndian.Uint16(descriptor[5:7]) == 0 || binary.LittleEndian.Uint16(descriptor[7:9]) == 0 {
		return false, nil
	}
	offset += 10 + gifPaletteSize(descriptor[9])
	start, err := input.read(offset, 2)
	if err != nil || start == nil {
		return false, err
	}
	return start[0] >= 2 && start[0] <= 8 && start[1] > 0 && int64(start[1])+2 <= input.size-offset, nil
}

func (input photoInput) webp() (bool, error) {
	header, err := input.read(0, 25)
	if err != nil || header == nil {
		return false, err
	}
	end := int64(binary.LittleEndian.Uint32(header[4:8])) + 8
	chunk := int64(binary.LittleEndian.Uint32(header[16:20]))
	if end > input.size || end < 25 || chunk < 5 || chunk+(chunk&1) > end-20 {
		return false, nil
	}
	switch string(header[12:16]) {
	case "VP8 ":
		frame, err := input.read(20, 10)
		return chunk >= 10 && frame != nil && frame[0]&1 == 0 && photoHeaderAt(frame, 3, "\x9d\x01\x2a") &&
			binary.LittleEndian.Uint16(frame[6:8])&0x3fff != 0 && binary.LittleEndian.Uint16(frame[8:10])&0x3fff != 0, err
	case "VP8L":
		return header[20] == 0x2f && header[24]&0xe0 == 0, nil
	case "VP8X":
		return chunk == 10 && end > 30 && header[20]&0xc1 == 0, nil
	default:
		return false, nil
	}
}

func (input photoInput) bmp() (bool, error) {
	header, err := input.read(0, 26)
	if err != nil || header == nil {
		return false, err
	}
	declared := int64(binary.LittleEndian.Uint32(header[2:6]))
	pixels := int64(binary.LittleEndian.Uint32(header[10:14]))
	dib := int64(binary.LittleEndian.Uint32(header[14:18]))
	if declared > input.size || pixels >= input.size || pixels < 14+dib || declared > 0 && pixels >= declared {
		return false, nil
	}
	switch dib {
	case 12:
		return binary.LittleEndian.Uint16(header[18:20]) > 0 && binary.LittleEndian.Uint16(header[20:22]) > 0 &&
			binary.LittleEndian.Uint16(header[22:24]) == 1 && bitmapDepth(binary.LittleEndian.Uint16(header[24:26])), nil
	case 16, 40, 52, 56, 64, 108, 124:
		fields, err := input.read(18, 12)
		if err != nil || fields == nil {
			return false, err
		}
		return int32(binary.LittleEndian.Uint32(fields[0:4])) > 0 && binary.LittleEndian.Uint32(fields[4:8]) != 0 &&
			binary.LittleEndian.Uint16(fields[8:10]) == 1 && bitmapDepth(binary.LittleEndian.Uint16(fields[10:12])), nil
	default:
		return false, nil
	}
}

func bitmapDepth(depth uint16) bool {
	switch depth {
	case 1, 2, 4, 8, 16, 24, 32:
		return true
	default:
		return false
	}
}

func (input photoInput) raf() (bool, error) {
	index, err := input.read(84, 8)
	if err != nil || index == nil {
		return false, err
	}
	offset := int64(binary.BigEndian.Uint32(index[:4]))
	length := int64(binary.BigEndian.Uint32(index[4:]))
	if offset < 92 || length < 3 || offset > input.size || length > input.size-offset {
		return false, nil
	}
	preview, err := input.read(offset, 3)
	return bytes.Equal(preview, []byte{0xff, 0xd8, 0xff}), err
}
