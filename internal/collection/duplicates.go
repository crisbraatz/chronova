package collection

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
)

const chunkSize = 64 * 1024

type duplicateKey struct {
	size   int64
	digest [sha256.Size]byte
}

func (scan *scanState) countDuplicates() error {
	sizes := make(map[int64]int)
	for _, file := range scan.files {
		sizes[file.info.Size()]++
	}

	groups := make(map[duplicateKey][]mediaFile)
	hashBuffer := make([]byte, chunkSize)
	compareBuffer := make([]byte, 2*chunkSize)
	for index, file := range scan.files {
		if err := scan.ctx.Err(); err != nil {
			return err
		}
		if sizes[file.info.Size()] < 2 {
			continue
		}

		key, err := scan.hashFile(file, hashBuffer)
		if err != nil {
			scan.markIssue(file.name, err)
			continue
		}
		matches := groups[key]
		keeper, comparable := scan.checkMatches(file, matches, compareBuffer)
		if keeper != "" {
			scan.files[index].duplicateOf = keeper
			counts := scan.formats[file.format]
			counts.Duplicates++
			scan.formats[file.format] = counts
		} else if comparable {
			groups[key] = append(matches, file)
		}
	}
	return scan.ctx.Err()
}

func (scan *scanState) checkMatches(file mediaFile, matches []mediaFile, buffer []byte) (keeper string, comparable bool) {
	for _, match := range matches {
		same, fileError, matchError := scan.equalFiles(file, match, buffer)
		if matchError != nil {
			scan.markIssue(match.name, matchError)
		}
		if fileError != nil {
			scan.markIssue(file.name, fileError)
			return "", false
		}
		if same && matchError == nil {
			return match.name, true
		}
	}
	return "", true
}

func (scan *scanState) hashFile(candidate mediaFile, buffer []byte) (duplicateKey, error) {
	file, err := scan.open(candidate)
	if err != nil {
		return duplicateKey{}, err
	}
	defer file.Close()

	hash := sha256.New()
	size := candidate.info.Size()
	reader := contextReader{ctx: scan.ctx, source: io.LimitReader(file, size)}
	read, err := io.CopyBuffer(hash, reader, buffer)
	if err != nil {
		return duplicateKey{}, err
	}
	if read != size || !scan.stillMatches(candidate, file) {
		return duplicateKey{}, errFileChanged
	}

	var digest [sha256.Size]byte
	hash.Sum(digest[:0])
	return duplicateKey{size: size, digest: digest}, nil
}

func (scan *scanState) equalFiles(first, second mediaFile, buffer []byte) (same bool, firstError, secondError error) {
	left, err := scan.open(first)
	if err != nil {
		return false, err, nil
	}
	defer left.Close()

	right, err := scan.open(second)
	if err != nil {
		return false, nil, err
	}
	defer right.Close()

	leftReader := contextReader{ctx: scan.ctx, source: left}
	rightReader := contextReader{ctx: scan.ctx, source: right}
	leftBuffer := buffer[:chunkSize]
	rightBuffer := buffer[chunkSize:]
	equal := true
	for remaining := first.info.Size(); remaining > 0; {
		length := min(int64(chunkSize), remaining)
		if _, err := io.ReadFull(leftReader, leftBuffer[:length]); err != nil {
			return false, err, nil
		}
		if _, err := io.ReadFull(rightReader, rightBuffer[:length]); err != nil {
			return false, nil, err
		}
		if !bytes.Equal(leftBuffer[:length], rightBuffer[:length]) {
			equal = false
			break
		}
		remaining -= length
	}

	if !scan.stillMatches(first, left) {
		firstError = errFileChanged
	}
	if !scan.stillMatches(second, right) {
		secondError = errFileChanged
	}
	return equal && firstError == nil && secondError == nil, firstError, secondError
}

type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.source.Read(buffer)
}

type contextReaderAt struct {
	ctx    context.Context
	source io.ReaderAt
}

func (reader contextReaderAt) ReadAt(buffer []byte, offset int64) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.source.ReadAt(buffer, offset)
}
