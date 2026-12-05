package bundle

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	magic       = "PYWAILS1"
	trailerSize = 16
	cacheDir    = "pywails"
)

var ErrNoPayload = errors.New("executable has no payload")

type Payload struct {
	*zip.Reader
	file   *os.File
	offset int64
	size   int64
}

func OpenPayload(path string) (*Payload, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	payload, err := readPayload(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	return payload, nil
}

func readPayload(file *os.File) (*Payload, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() < trailerSize {
		return nil, ErrNoPayload
	}
	trailer := make([]byte, trailerSize)
	if _, err := file.ReadAt(trailer, info.Size()-trailerSize); err != nil {
		return nil, err
	}
	if string(trailer[8:]) != magic {
		return nil, ErrNoPayload
	}
	size := int64(binary.BigEndian.Uint64(trailer[:8]))
	offset := info.Size() - trailerSize - size
	if size <= 0 || offset < 0 {
		return nil, ErrNoPayload
	}
	reader, err := zip.NewReader(io.NewSectionReader(file, offset, size), size)
	if err != nil {
		return nil, err
	}
	return &Payload{Reader: reader, file: file, offset: offset, size: size}, nil
}

func (p *Payload) Close() error {
	return p.file.Close()
}

func (p *Payload) digest() (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, io.NewSectionReader(p.file, p.offset, p.size)); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil))[:16], nil
}

func Unpack(p *Payload) (string, error) {
	digest, err := p.digest()
	if err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	target := filepath.Join(cache, cacheDir, digest)
	if _, err := os.Stat(target); err == nil {
		return target, nil
	}
	staging := target + ".partial"
	os.RemoveAll(staging)
	if err := p.extract(staging); err != nil {
		os.RemoveAll(staging)
		return "", err
	}
	if err := os.Rename(staging, target); err != nil {
		os.RemoveAll(staging)
		if _, statErr := os.Stat(target); statErr != nil {
			return "", err
		}
	}
	return target, nil
}

func (p *Payload) extract(dir string) error {
	for _, entry := range p.File {
		if !fs.ValidPath(entry.Name) {
			return fmt.Errorf("invalid payload entry %q", entry.Name)
		}
		target := filepath.Join(dir, filepath.FromSlash(entry.Name))
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := extractFile(entry, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(entry *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, entry.Mode())
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, source); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}
