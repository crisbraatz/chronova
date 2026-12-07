package capturetime

import (
	"encoding/binary"
	"strings"
	"time"
)

type tiffReader struct {
	metadataSource
	order binary.ByteOrder
	large bool
}

type originalFields struct {
	date      string
	offset    string
	fraction  string
	directory uint64
}

func exifTime(source metadataSource) (time.Time, error) {
	header, err := source.read(0, 8)
	if err != nil || header == nil {
		return time.Time{}, err
	}
	reader := tiffReader{metadataSource: source}
	switch string(header[:2]) {
	case "II":
		reader.order = binary.LittleEndian
	case "MM":
		reader.order = binary.BigEndian
	default:
		return time.Time{}, nil
	}

	offset := uint64(reader.order.Uint32(header[4:]))
	switch reader.order.Uint16(header[2:4]) {
	case 42, 0x4f52, 0x5352, 0x55:
	case 43:
		bigHeader, err := source.read(4, 12)
		if err != nil || bigHeader == nil {
			return time.Time{}, err
		}
		if reader.order.Uint16(bigHeader[:2]) != 8 || reader.order.Uint16(bigHeader[2:4]) != 0 {
			return time.Time{}, nil
		}
		reader.large = true
		offset = reader.order.Uint64(bigHeader[4:])
	default:
		return time.Time{}, nil
	}

	fields, err := reader.directory(offset)
	if err != nil {
		return time.Time{}, err
	}
	if fields.directory != 0 && fields.directory != offset {
		exif, err := reader.directory(fields.directory)
		if err != nil {
			return time.Time{}, err
		}
		if date := exif.captureTime(); !date.IsZero() {
			return date, nil
		}
	}
	return fields.captureTime(), nil
}

func (reader tiffReader) directory(offset uint64) (originalFields, error) {
	minimum, countSize, entrySize := uint64(8), 2, 12
	if reader.large {
		minimum, countSize, entrySize = 16, 8, 20
	}
	if offset < minimum || offset > uint64(reader.length) {
		return originalFields{}, nil
	}

	field, err := reader.read(int64(offset), countSize)
	if err != nil || field == nil {
		return originalFields{}, err
	}
	count := uint64(reader.order.Uint16(field))
	if reader.large {
		count = reader.order.Uint64(field)
	}
	if count > 4096 {
		return originalFields{}, nil
	}
	entries, err := reader.read(int64(offset)+int64(countSize), int(count)*entrySize)
	if err != nil || entries == nil {
		return originalFields{}, err
	}

	var fields originalFields
	for index := range int(count) {
		entry := entries[index*entrySize : (index+1)*entrySize]
		var target *string
		switch reader.order.Uint16(entry) {
		case 34665:
			fields.directory = reader.exifDirectoryPointer(entry)
		case 36867:
			target = &fields.date
		case 36881:
			target = &fields.offset
		case 37521:
			target = &fields.fraction
		}
		if target != nil {
			text, err := reader.ascii(entry)
			if err != nil {
				return originalFields{}, err
			}
			*target = text
		}
	}
	return fields, nil
}

func (reader tiffReader) entryValue(entry []byte) (uint64, []byte) {
	if reader.large {
		return reader.order.Uint64(entry[4:12]), entry[12:20]
	}
	return uint64(reader.order.Uint32(entry[4:8])), entry[8:12]
}

func (reader tiffReader) exifDirectoryPointer(entry []byte) uint64 {
	count, value := reader.entryValue(entry)
	if count != 1 {
		return 0
	}
	switch reader.order.Uint16(entry[2:4]) {
	case 4, 13:
		return uint64(reader.order.Uint32(value))
	case 16, 18:
		if reader.large {
			return reader.order.Uint64(value)
		}
	}
	return 0
}

func (reader tiffReader) ascii(entry []byte) (string, error) {
	count, inline := reader.entryValue(entry)
	if reader.order.Uint16(entry[2:4]) != 2 || count == 0 || count > 128 {
		return "", nil
	}
	if count <= uint64(len(inline)) {
		return strings.Trim(string(inline[:count]), " \x00"), nil
	}

	offset := uint64(reader.order.Uint32(inline))
	if reader.large {
		offset = reader.order.Uint64(inline)
	}
	if offset > uint64(reader.length) {
		return "", nil
	}
	value, err := reader.read(int64(offset), int(count))
	return strings.Trim(string(value), " \x00"), err
}

func (fields originalFields) captureTime() time.Time {
	const exifLayout = "2006:01:02 15:04:05"
	if len(fields.date) != len(exifLayout) {
		return time.Time{}
	}

	date := fields.date
	layout := exifLayout
	fraction := fields.fraction
	if fraction != "" && strings.IndexFunc(fraction, func(r rune) bool { return r < '0' || r > '9' }) == -1 {
		date += "." + fraction[:min(9, len(fraction))]
	}
	if validExifOffset(fields.offset) {
		date += fields.offset
		layout += "-07:00"
	}

	capture, err := time.Parse(layout, date)
	if err != nil || capture.Year() <= 0 {
		return time.Time{}
	}
	return capture.UTC()
}

func validExifOffset(offset string) bool {
	if len(offset) != 6 || offset[0] != '+' && offset[0] != '-' || offset[3] != ':' {
		return false
	}
	for _, index := range []int{1, 2, 4, 5} {
		if offset[index] < '0' || offset[index] > '9' {
			return false
		}
	}
	return offset[1:3] < "24" && offset[4:6] < "60"
}
