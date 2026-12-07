package capturetime

import (
	"encoding/binary"
	"time"
)

func isoPhotoTime(source metadataSource, format string) (time.Time, error) {
	reader := &isoReader{remaining: 4096}
	var result time.Time
	err := reader.forEachBox(source, func(box isoBox) (bool, error) {
		var err error
		switch {
		case format == "JPEG XL" && box.kind == "Exif":
			result, err = offsetExif(box.payload)
		case format == "CR3" && box.kind == "moov":
			result, err = reader.canonExif(box.payload)
		case (format == "AVIF" || format == "HEIC/HEIF") && box.kind == "meta":
			result, err = reader.heifExif(source, box.payload)
		}
		return !result.IsZero(), err
	})
	return result, err
}

func offsetExif(source metadataSource) (time.Time, error) {
	offset, err := source.read(0, 4)
	if err != nil || offset == nil {
		return time.Time{}, err
	}
	start := int64(binary.BigEndian.Uint32(offset)) + 4
	tiff, ok := source.slice(start, source.length-start)
	if !ok {
		return time.Time{}, nil
	}
	return exifTime(tiff)
}

func (reader *isoReader) canonExif(source metadataSource) (time.Time, error) {
	var date time.Time
	err := reader.forEachBox(source, func(box isoBox) (bool, error) {
		if box.kind != "uuid" || box.payload.length < 16 {
			return false, nil
		}

		metadata, _ := box.payload.slice(16, box.payload.length-16)
		return false, reader.forEachBox(metadata, func(child isoBox) (bool, error) {
			if child.kind != "CMT1" && child.kind != "CMT2" {
				return false, nil
			}
			value, err := exifTime(child.payload)
			if !value.IsZero() {
				date = value
			}
			return child.kind == "CMT2" && !date.IsZero(), err
		})
	})
	return date, err
}

func (reader *isoReader) heifExif(file, meta metadataSource) (time.Time, error) {
	if meta.length < 4 {
		return time.Time{}, nil
	}
	content, _ := meta.slice(4, meta.length-4)
	var locations, items, embedded metadataSource
	err := reader.forEachBox(content, func(box isoBox) (bool, error) {
		switch box.kind {
		case "iinf":
			items = box.payload
		case "iloc":
			locations = box.payload
		case "idat":
			embedded = box.payload
		}
		return false, nil
	})
	if err != nil {
		return time.Time{}, err
	}

	item, err := reader.exifItemID(items)
	if err != nil || item == 0 {
		return time.Time{}, err
	}
	payload, err := heifExifExtent(file, embedded, locations, item)
	if err != nil || payload.length == 0 {
		return time.Time{}, err
	}
	return offsetExif(payload)
}

func (reader *isoReader) exifItemID(items metadataSource) (uint32, error) {
	header, err := items.read(0, 6)
	if err != nil || header == nil {
		return 0, err
	}
	skip := int64(6)
	if header[0] != 0 {
		skip = 8
	}
	content, ok := items.slice(skip, items.length-skip)
	if !ok {
		return 0, nil
	}

	var id uint32
	err = reader.forEachBox(content, func(box isoBox) (bool, error) {
		if box.kind != "infe" {
			return false, nil
		}
		info, err := box.payload.read(0, int(min(14, box.payload.length)))
		if err != nil || len(info) < 12 {
			return false, err
		}
		switch info[0] {
		case 2:
			if string(info[8:12]) == "Exif" {
				id = uint32(binary.BigEndian.Uint16(info[4:6]))
			}
		case 3:
			if len(info) >= 14 && string(info[10:14]) == "Exif" {
				id = binary.BigEndian.Uint32(info[4:8])
			}
		}
		return id != 0, nil
	})
	return id, err
}

func heifExifExtent(file, embedded, locations metadataSource, wanted uint32) (metadataSource, error) {
	if locations.length < 8 || locations.length > 256<<10 {
		return metadataSource{}, nil
	}
	data, err := locations.read(0, int(locations.length))
	if err != nil || data[0] > 2 {
		return metadataSource{}, err
	}
	version := data[0]
	offsetWidth, lengthWidth := int(data[4]>>4), int(data[4]&15)
	baseWidth, indexWidth := int(data[5]>>4), 0
	if version > 0 {
		indexWidth = int(data[5] & 15)
	}

	values := heifValues{data: data[6:]}
	idWidth := 2
	if version == 2 {
		idWidth = 4
	}
	itemCount := values.read(idWidth)
	for index := uint64(0); index < itemCount && index < 4096 && !values.invalid; index++ {
		id := values.read(idWidth)
		method := uint64(0)
		if version > 0 {
			method = values.read(2) & 15
		}
		reference := values.read(2)
		base := values.read(baseWidth)
		extentCount := values.read(2)
		entryWidth := indexWidth + offsetWidth + lengthWidth
		if id != uint64(wanted) {
			values.skip(extentCount * uint64(entryWidth))
			continue
		}
		if extentCount != 1 || reference != 0 || method > 1 {
			return metadataSource{}, nil
		}
		values.read(indexWidth)
		offset, length := values.read(offsetWidth), values.read(lengthWidth)
		extentSource := file
		if method == 1 {
			extentSource = embedded
		}
		end := uint64(extentSource.length)
		if values.invalid || base > end || offset > end-base || length > end-base-offset {
			return metadataSource{}, nil
		}
		payload, _ := extentSource.slice(int64(base+offset), int64(length))
		return payload, nil
	}
	return metadataSource{}, nil
}

type heifValues struct {
	data    []byte
	invalid bool
}

func (values *heifValues) skip(count uint64) {
	if count > uint64(len(values.data)) {
		values.invalid = true
		return
	}
	values.data = values.data[count:]
}

func (values *heifValues) read(width int) uint64 {
	if width > 8 || width > len(values.data) {
		values.invalid = true
		return 0
	}
	var field uint64
	for _, part := range values.data[:width] {
		field = field<<8 | uint64(part)
	}
	values.data = values.data[width:]
	return field
}
