package mediaformat

import "encoding/binary"

// The longest SizeHeader uses 68 bits. Keep enough bytes for the signature,
// that header, and at least the beginning of the metadata and frame data.
const jpegXLProbeSize = 13

func (input photoInput) jpegXLContainer() (bool, error) {
	walker := photoBoxWalker{input: input, remaining: 4096}
	var prefix []byte
	var expectedIndex uint32
	for offset := int64(12); offset < input.size; {
		box, err := walker.next(offset, input.size)
		if err != nil || box.end == 0 {
			return false, err
		}
		offset = box.end
		switch box.kind {
		case "jxlc":
			if expectedIndex != 0 {
				return false, nil
			}
			data, err := input.read(box.payload, int(min(jpegXLProbeSize, box.end-box.payload)))
			return validJPEGXLHeader(data), err
		case "jxlp":
			if box.end-box.payload < 4 {
				return false, nil
			}
			indexBytes, err := input.read(box.payload, 4)
			if err != nil {
				return false, err
			}
			index := binary.BigEndian.Uint32(indexBytes)
			if index&0x7fffffff != expectedIndex {
				return false, nil
			}
			expectedIndex++
			box.payload += 4
			data, err := input.read(box.payload, int(min(int64(jpegXLProbeSize-len(prefix)), box.end-box.payload)))
			if err != nil {
				return false, err
			}
			prefix = append(prefix, data...)
			if len(prefix) >= jpegXLProbeSize || index&0x80000000 != 0 {
				return validJPEGXLHeader(prefix), nil
			}
		}
	}
	return false, nil
}

func validJPEGXLHeader(data []byte) bool {
	if !photoHeaderAt(data, 0, "\xff\x0a") {
		return false
	}
	// ISO/IEC 18181-1 SizeHeader, in least-significant-bit-first order:
	// https://github.com/libjxl/libjxl/blob/main/lib/jxl/headers.cc
	reader := jpegXLBits{data: data[2:]}
	small := reader.bits(1) == 1
	reader.dimension(small)
	ratio := reader.bits(3)
	if ratio == 0 {
		reader.dimension(small)
	}
	// A signature or size-only header does not contain image data.
	return reader.pos+16 <= len(reader.data)*8
}

type jpegXLBits struct {
	data []byte
	pos  int
}

func (reader *jpegXLBits) bits(width int) uint32 {
	if reader.pos+width > len(reader.data)*8 {
		reader.pos = len(reader.data)*8 + 1
		return 0
	}
	var value uint32
	for shift := range width {
		value |= uint32((reader.data[reader.pos/8]>>(reader.pos%8))&1) << shift
		reader.pos++
	}
	return value
}

func (reader *jpegXLBits) dimension(small bool) {
	if small {
		reader.bits(5)
		return
	}
	widths := [...]int{9, 13, 18, 30}
	reader.bits(widths[reader.bits(2)])
}
