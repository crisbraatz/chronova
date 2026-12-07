package mediaformat

import (
	"encoding/binary"
)

func (input photoInput) tiff(header []byte) (string, error) {
	if len(header) < 8 {
		return "", nil
	}
	var order binary.ByteOrder = binary.LittleEndian
	if header[0] == 'M' {
		order = binary.BigEndian
	}

	format := "TIFF"
	switch order.Uint16(header[2:4]) {
	case 42:
		if photoHeaderAt(header, 8, "CR\x02\x00") {
			if len(header) < 16 {
				return "", nil
			}
			format = "CR2"
		}
	case 43:
		if len(header) < 16 || order.Uint16(header[4:6]) != 8 || order.Uint16(header[6:8]) != 0 {
			return "", nil
		}
		return input.tiffDirectory(order, order.Uint64(header[8:16]), true, format)
	case 0x4f52, 0x5352:
		format = "ORF"
	case 0x55:
		if order != binary.LittleEndian {
			return "", nil
		}
		format = "RW2"
	default:
		return "", nil
	}
	return input.tiffDirectory(order, uint64(order.Uint32(header[4:8])), false, format)
}

func (input photoInput) tiffDirectory(order binary.ByteOrder, offset uint64, large bool, format string) (string, error) {
	headerSize, countSize, entrySize, nextSize := 8, 2, 12, 4
	if format == "CR2" {
		headerSize = 16
	}
	if large {
		headerSize, countSize, entrySize, nextSize = 16, 8, 20, 8
	}
	if offset < uint64(headerSize) || offset > uint64(input.size) {
		return "", nil
	}

	countField, err := input.read(int64(offset), countSize)
	if err != nil || countField == nil {
		return "", err
	}
	count := uint64(order.Uint16(countField))
	if large {
		count = order.Uint64(countField)
	}
	if count == 0 || count > 4096 {
		return "", nil
	}
	entries, err := input.read(int64(offset)+int64(countSize), int(count)*entrySize+nextSize)
	if err != nil || entries == nil {
		return "", err
	}
	if format != "TIFF" {
		return format, nil
	}
	var width, height bool
	for index := range int(count) {
		entry := entries[index*entrySize : (index+1)*entrySize]
		switch order.Uint16(entry) {
		case 256:
			width = tiffDimension(entry, order, large)
		case 257:
			height = tiffDimension(entry, order, large)
		case 50706:
			typeID := order.Uint16(entry[2:4])
			if (large && order.Uint64(entry[4:12]) == 4 && entry[12] != 0 ||
				!large && order.Uint32(entry[4:8]) == 4 && entry[8] != 0) && typeID == 1 {
				format = "DNG"
			}
		}
	}
	if width && height || format == "DNG" {
		return format, nil
	}
	return "", nil
}

func tiffDimension(entry []byte, order binary.ByteOrder, large bool) bool {
	value := entry[8:]
	if large {
		if order.Uint64(entry[4:12]) != 1 {
			return false
		}
		value = entry[12:]
	} else if order.Uint32(entry[4:8]) != 1 {
		return false
	}

	switch order.Uint16(entry[2:4]) {
	case 3:
		return order.Uint16(value) > 0
	case 4:
		return order.Uint32(value) > 0
	case 16:
		return large && order.Uint64(value) > 0
	default:
		return false
	}
}

type photoBox struct {
	kind    string
	payload int64
	end     int64
}

type photoBoxWalker struct {
	input     photoInput
	remaining int
}

func (walker *photoBoxWalker) next(offset, limit int64) (photoBox, error) {
	if walker.remaining == 0 || limit-offset < 8 {
		return photoBox{}, nil
	}
	walker.remaining--
	header, err := walker.input.read(offset, 8)
	if err != nil || header == nil {
		return photoBox{}, err
	}
	size := uint64(binary.BigEndian.Uint32(header[:4]))
	headerSize := int64(8)
	switch size {
	case 0:
		size = uint64(limit - offset)
	case 1:
		if limit-offset < 16 {
			return photoBox{}, nil
		}
		extended, err := walker.input.read(offset+8, 8)
		if err != nil || extended == nil {
			return photoBox{}, err
		}
		size = binary.BigEndian.Uint64(extended)
		headerSize = 16
	}
	if size < uint64(headerSize) || size > uint64(limit-offset) {
		return photoBox{}, nil
	}
	return photoBox{kind: string(header[4:8]), payload: offset + headerSize, end: offset + int64(size)}, nil
}

func (input photoInput) isoPhoto() (string, error) {
	walker := photoBoxWalker{input: input, remaining: 4096}
	fileType, err := walker.next(0, input.size)
	if err != nil || fileType.kind != "ftyp" {
		return "", err
	}
	size := fileType.end - fileType.payload
	if size < 8 || size > 4096 || size%4 != 0 {
		return "", nil
	}
	brands, err := input.read(fileType.payload, int(size))
	if err != nil {
		return "", err
	}
	format := isoPhotoFormat(brands)
	if format == "" {
		return "", nil
	}

	primaryImageBrand := isoPhotoBrand(string(brands[:4])) != ""
	var foundPhoto bool
	for offset := fileType.end; offset < input.size; {
		box, err := walker.next(offset, input.size)
		if err != nil || box.end == 0 {
			return "", err
		}
		offset = box.end
		var verified bool
		switch box.kind {
		case "meta":
			if format != "CR3" && box.end-box.payload >= 4 {
				verified, err = walker.verifyPictureMetadata(box.payload+4, box.end)
			}
		case "moov":
			if format == "CR3" {
				verified, err = walker.findPath(box.payload, box.end, []string{"trak", "mdia", "minf", "stbl", "stsd"}, walker.canonRawSample)
			} else {
				path := []string{"trak", "mdia", "hdlr"}
				if !primaryImageBrand {
					hasVideo, err := walker.findPath(box.payload, box.end, path, func(handler photoBox) (bool, error) {
						return walker.hasHandler(handler, "vide")
					})
					if err != nil || hasVideo {
						return "", err
					}
				}
				verified, err = walker.findPath(box.payload, box.end, path, walker.pictureHandler)
			}
		}
		if err != nil {
			return "", err
		}
		if verified {
			if primaryImageBrand {
				return format, nil
			}
			foundPhoto = true
		}
	}
	if foundPhoto {
		return format, nil
	}
	return "", nil
}

func isoPhotoFormat(brands []byte) string {
	primary := string(brands[:4])
	if format := isoPhotoBrand(primary); format != "" && primary != "mif1" && primary != "msf1" {
		return format
	}
	format := isoPhotoBrand(primary)
	for offset := 8; offset < len(brands); offset += 4 {
		candidate := isoPhotoBrand(string(brands[offset : offset+4]))
		if candidate == "AVIF" || candidate == "CR3" {
			return candidate
		}
		if format == "" {
			format = candidate
		}
	}
	return format
}

func isoPhotoBrand(brand string) string {
	switch brand {
	case "avif", "avis":
		return "AVIF"
	case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
		return "HEIC/HEIF"
	case "crx ":
		return "CR3"
	default:
		return ""
	}
}

func (walker *photoBoxWalker) verifyPictureMetadata(offset, limit int64) (bool, error) {
	var primaryItem, pictureHandler bool
	for offset < limit {
		box, err := walker.next(offset, limit)
		if err != nil || box.end == 0 {
			return false, err
		}
		offset = box.end
		switch box.kind {
		case "pitm":
			primaryItem = box.end-box.payload >= 6
		case "hdlr":
			hasPicture, err := walker.pictureHandler(box)
			if err != nil {
				return false, err
			}
			pictureHandler = hasPicture
		}
		if primaryItem && pictureHandler {
			return true, nil
		}
	}
	return false, nil
}

func (walker *photoBoxWalker) findPath(offset, limit int64, path []string, inspect func(photoBox) (bool, error)) (bool, error) {
	for offset < limit {
		box, err := walker.next(offset, limit)
		if err != nil || box.end == 0 {
			return false, err
		}
		offset = box.end
		if box.kind != path[0] {
			continue
		}
		var found bool
		if len(path) == 1 {
			found, err = inspect(box)
		} else {
			found, err = walker.findPath(box.payload, box.end, path[1:], inspect)
		}
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

func (walker *photoBoxWalker) canonRawSample(box photoBox) (bool, error) {
	if box.end-box.payload < 8 {
		return false, nil
	}
	entryCount, err := walker.input.read(box.payload+4, 4)
	if err != nil {
		return false, err
	}
	offset := box.payload + 8
	for range binary.BigEndian.Uint32(entryCount) {
		entry, err := walker.next(offset, box.end)
		if err != nil || entry.end == 0 {
			return false, err
		}
		if entry.kind == "CRAW" && entry.end-entry.payload >= 78 {
			return true, nil
		}
		offset = entry.end
	}
	return false, nil
}

func (walker *photoBoxWalker) pictureHandler(box photoBox) (bool, error) {
	return walker.hasHandler(box, "pict")
}

func (walker *photoBoxWalker) hasHandler(box photoBox, kind string) (bool, error) {
	if box.end-box.payload < 12 {
		return false, nil
	}
	handler, err := walker.input.read(box.payload+8, 4)
	return photoHeaderAt(handler, 0, kind), err
}
