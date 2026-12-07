package capturetime

import (
	"encoding/binary"
	"strings"
	"time"
)

type isoBox struct {
	kind    string
	payload metadataSource
}

type isoReader struct {
	remaining int
}

// forEachBox walks only immediate children. The shared read budget applies to
// all levels, including nested metadata and large collections of empty boxes.
func (reader *isoReader) forEachBox(source metadataSource, visit func(isoBox) (bool, error)) error {
	for offset := int64(0); source.length-offset >= 8 && reader.remaining > 0; {
		reader.remaining--
		header, err := source.read(offset, 8)
		if err != nil {
			return err
		}

		length := uint64(binary.BigEndian.Uint32(header))
		headerSize := int64(8)
		switch length {
		case 0:
			length = uint64(source.length - offset)
		case 1:
			extended, err := source.read(offset+8, 8)
			if err != nil || extended == nil {
				return err
			}
			length = binary.BigEndian.Uint64(extended)
			headerSize = 16
		}
		if length < uint64(headerSize) || length > uint64(source.length-offset) {
			return nil
		}

		payload, _ := source.slice(offset+headerSize, int64(length)-headerSize)
		stop, err := visit(isoBox{kind: string(header[4:]), payload: payload})
		if err != nil || stop {
			return err
		}
		offset += int64(length)
	}
	return nil
}

func (reader *isoReader) findBox(source metadataSource, kind string) (metadataSource, error) {
	var found metadataSource
	err := reader.forEachBox(source, func(box isoBox) (bool, error) {
		if box.kind != kind {
			return false, nil
		}
		found = box.payload
		return true, nil
	})
	return found, err
}

func (reader *isoReader) metaContents(source metadataSource) (metadataSource, error) {
	prefix, err := source.read(0, 4)
	if err != nil || prefix == nil {
		return metadataSource{}, err
	}
	// QuickTime also permits meta containers without FullBox version and flags.
	if binary.BigEndian.Uint32(prefix) == 0 {
		source, _ = source.slice(4, source.length-4)
	}
	return source, nil
}

func movieTime(source metadataSource) (time.Time, error) {
	reader := &isoReader{remaining: 4096}
	var original, created time.Time
	err := reader.forEachBox(source, func(box isoBox) (bool, error) {
		var err error
		switch box.kind {
		case "moov":
			original, created, err = reader.movieDates(box.payload)
		case "meta":
			original, err = reader.originalMovieDate(box.payload)
		}
		return !original.IsZero(), err
	})
	if err != nil || !original.IsZero() {
		return original, err
	}
	return created, nil
}

func (reader *isoReader) movieDates(source metadataSource) (time.Time, time.Time, error) {
	var original, created time.Time
	err := reader.forEachBox(source, func(box isoBox) (bool, error) {
		var err error
		switch box.kind {
		case "mvhd":
			created, err = movieHeaderTime(box.payload)
		case "meta":
			original, err = reader.originalMovieDate(box.payload)
		case "udta":
			err = reader.forEachBox(box.payload, func(child isoBox) (bool, error) {
				if child.kind != "meta" {
					return false, nil
				}
				original, err = reader.originalMovieDate(child.payload)
				return !original.IsZero(), err
			})
		}
		return !original.IsZero(), err
	})
	return original, created, err
}

func movieHeaderTime(source metadataSource) (time.Time, error) {
	header, err := source.read(0, 8)
	if err != nil || header == nil {
		return time.Time{}, err
	}

	var seconds uint64
	switch header[0] {
	case 0:
		seconds = uint64(binary.BigEndian.Uint32(header[4:]))
	case 1:
		extended, err := source.read(4, 8)
		if err != nil || extended == nil {
			return time.Time{}, err
		}
		seconds = binary.BigEndian.Uint64(extended)
	}
	const epochOffset = 2082844800 // Seconds from 1904-01-01 to the Unix epoch.
	const lastCivilSecond = 253402300799
	if seconds == 0 || seconds > lastCivilSecond+epochOffset {
		return time.Time{}, nil
	}
	return time.Unix(int64(seconds)-epochOffset, 0).UTC(), nil
}

func (reader *isoReader) originalMovieDate(source metadataSource) (time.Time, error) {
	meta, err := reader.metaContents(source)
	if err != nil || meta.length == 0 {
		return time.Time{}, err
	}
	var keys, values metadataSource
	err = reader.forEachBox(meta, func(box isoBox) (bool, error) {
		switch box.kind {
		case "keys":
			keys = box.payload
		case "ilst":
			values = box.payload
		}
		return keys.length > 0 && values.length > 0, nil
	})
	if err != nil || keys.length == 0 || values.length == 0 {
		return time.Time{}, err
	}

	index, err := reader.creationDateKey(keys)
	if err != nil || index == 0 {
		return time.Time{}, err
	}
	var result time.Time
	err = reader.forEachBox(values, func(box isoBox) (bool, error) {
		if binary.BigEndian.Uint32([]byte(box.kind)) != index {
			return false, nil
		}
		data, err := reader.findBox(box.payload, "data")
		if err != nil || data.length < 9 || data.length > 136 {
			return true, err
		}
		payload, err := data.read(0, int(data.length))
		if err != nil {
			return true, err
		}
		if encoding := binary.BigEndian.Uint32(payload[:4]); encoding == 1 || encoding == 0 {
			result = parseMovieDate(strings.Trim(string(payload[8:]), " \x00"))
		}
		return true, nil
	})
	return result, err
}

func (reader *isoReader) creationDateKey(source metadataSource) (uint32, error) {
	header, err := source.read(0, 8)
	if err != nil || header == nil {
		return 0, err
	}
	const captureKey = "com.apple.quicktime.creationdate"
	count := binary.BigEndian.Uint32(header[4:])
	offset := int64(8)
	for index := uint32(1); index <= count && reader.remaining > 0; index++ {
		reader.remaining--
		field, err := source.read(offset, 8)
		if err != nil || field == nil {
			return 0, err
		}
		length := int64(binary.BigEndian.Uint32(field))
		if length < 8 || length > source.length-offset {
			return 0, nil
		}
		if string(field[4:]) == "mdta" && length == 8+int64(len(captureKey)) {
			key, err := source.read(offset+8, len(captureKey))
			if err != nil || string(key) == captureKey {
				return index, err
			}
		}
		offset += length
	}
	return 0, nil
}

func parseMovieDate(value string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05-0700",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05-0700",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	} {
		date, err := time.Parse(layout, value)
		if err == nil && date.Year() > 0 {
			return date.UTC()
		}
	}
	return time.Time{}
}
