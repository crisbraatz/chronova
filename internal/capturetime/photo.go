package capturetime

import (
	"encoding/binary"
	"time"
)

func jpegTime(source metadataSource) (time.Time, error) {
	signature, err := source.read(0, 2)
	if err != nil || string(signature) != "\xff\xd8" {
		return time.Time{}, err
	}

	for offset, remaining := int64(2), 4096; remaining > 0; remaining-- {
		marker, err := source.read(offset, 2)
		if err != nil || marker == nil || marker[0] != 0xff {
			return time.Time{}, err
		}
		switch marker[1] {
		case 0xff:
			offset++
			continue
		case 0xd9, 0xda:
			return time.Time{}, nil
		}

		field, err := source.read(offset+2, 2)
		if err != nil || field == nil {
			return time.Time{}, err
		}
		length := int64(binary.BigEndian.Uint16(field))
		payload, ok := source.slice(offset+4, length-2)
		if !ok {
			return time.Time{}, nil
		}
		if marker[1] == 0xe1 {
			date, err := prefixedExif(payload, true)
			if err != nil || !date.IsZero() {
				return date, err
			}
		}
		offset += 2 + length
	}
	return time.Time{}, nil
}

func pngTime(source metadataSource) (time.Time, error) {
	for offset, remaining := int64(8), 4096; remaining > 0; remaining-- {
		header, err := source.read(offset, 8)
		if err != nil || header == nil {
			return time.Time{}, err
		}
		length := int64(binary.BigEndian.Uint32(header))
		if length >= 1<<31 || length > source.length-offset-12 {
			return time.Time{}, nil
		}
		switch string(header[4:]) {
		case "eXIf":
			payload, _ := source.slice(offset+8, length)
			return exifTime(payload)
		case "IEND":
			return time.Time{}, nil
		}
		offset += length + 12
	}
	return time.Time{}, nil
}

func webpTime(source metadataSource) (time.Time, error) {
	header, err := source.read(0, 12)
	if err != nil || header == nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WEBP" {
		return time.Time{}, err
	}
	end := int64(binary.LittleEndian.Uint32(header[4:8])) + 8
	if end > source.length {
		return time.Time{}, nil
	}
	for offset, remaining := int64(12), 4096; remaining > 0 && end-offset >= 8; remaining-- {
		chunk, err := source.read(offset, 8)
		if err != nil {
			return time.Time{}, err
		}
		length := int64(binary.LittleEndian.Uint32(chunk[4:]))
		paddedLength := length + length%2
		if paddedLength > end-offset-8 {
			return time.Time{}, nil
		}
		if string(chunk[:4]) == "EXIF" {
			payload, _ := source.slice(offset+8, length)
			return prefixedExif(payload, false)
		}
		offset += paddedLength + 8
	}
	return time.Time{}, nil
}

func rafTime(source metadataSource) (time.Time, error) {
	index, err := source.read(84, 8)
	if err != nil || index == nil {
		return time.Time{}, err
	}
	offset := int64(binary.BigEndian.Uint32(index[:4]))
	length := int64(binary.BigEndian.Uint32(index[4:]))
	if offset < 92 {
		return time.Time{}, nil
	}
	preview, ok := source.slice(offset, length)
	if !ok {
		return time.Time{}, nil
	}
	return jpegTime(preview)
}

func prefixedExif(source metadataSource, requirePrefix bool) (time.Time, error) {
	prefix, err := source.read(0, 6)
	if err != nil {
		return time.Time{}, err
	}
	if string(prefix) == "Exif\x00\x00" {
		source, _ = source.slice(6, source.length-6)
	} else if requirePrefix {
		return time.Time{}, nil
	}
	return exifTime(source)
}
