package mediaformat

import "io"

// Kind distinguishes photos from videos.
type Kind uint8

const (
	Photo Kind = iota + 1
	Video
)

// Format identifies a supported media format by its content.
type Format struct {
	Kind Kind
	Name string
}

// Detect identifies a format from a seekable file, or returns zero for unsupported content.
func Detect(source io.ReaderAt, size int64) (Format, error) {
	if size <= 0 {
		return Format{}, nil
	}

	name, err := detectPhoto(source, size)
	if err != nil {
		return Format{}, err
	}
	if name != "" {
		return Format{Kind: Photo, Name: name}, nil
	}

	name, err = detectVideo(source, size)
	if err != nil {
		return Format{}, err
	}
	if name != "" {
		return Format{Kind: Video, Name: name}, nil
	}
	return Format{}, nil
}
