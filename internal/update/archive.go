package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
)

func archiveExtension(target string) string {
	if strings.HasSuffix(target, ".zip") {
		return "zip"
	}
	return "tar.gz"
}

func extract(archive, member, path string) error {
	if strings.HasSuffix(archive, ".zip") {
		z, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, entry := range z.File {
			if entry.Name == member && entry.Mode().IsRegular() {
				r, err := entry.Open()
				if err != nil {
					return err
				}
				defer r.Close()
				return writeBinary(path, r)
			}
		}
		return errors.New("release archive is missing the executable")
	}

	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	reader := tar.NewReader(io.LimitReader(gz, 2*maxBinarySize))
	for {
		entry, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("release archive is missing the executable")
		}
		if err != nil {
			return err
		}
		if entry.Name == member && entry.Typeflag == tar.TypeReg {
			return writeBinary(path, reader)
		}
	}
}

func writeBinary(path string, source io.Reader) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(f, io.LimitReader(source, maxBinarySize+1))
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return err
	}
	if n == 0 || n > maxBinarySize {
		return errors.New("invalid release executable size")
	}
	return nil
}

func binaryHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum := sha256.New()
	n, err := io.Copy(sum, io.LimitReader(f, maxBinarySize+1))
	if err != nil || n == 0 || n > maxBinarySize {
		return "", errors.New("could not verify existing executable")
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
