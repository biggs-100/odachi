package designserver

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// maxScreenshotBytes bounds the image one comment may carry: a screenshot of
// what a person saw, not a document a page can use as storage.
const maxScreenshotBytes = 5 << 20

// errScreenshotTooLarge marks a decoded screenshot past maxScreenshotBytes, so
// the handler answers 413 where every other refusal is a 400.
var errScreenshotTooLarge = errors.New("screenshot past the size cap")

// screenshotBytes is a decoded, sniffed image ready to store.
type screenshotBytes struct {
	raw []byte
	ext string
}

// decodeScreenshot turns the base64 a canvas sends into bytes whose type is
// read from the image itself: the name a sender gives a file is a claim, the
// magic bytes at its head are the evidence.
func decodeScreenshot(data string) (screenshotBytes, error) {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return screenshotBytes{}, fmt.Errorf("the screenshot is not base64 image data: %v", err)
	}
	if len(raw) > maxScreenshotBytes {
		return screenshotBytes{}, fmt.Errorf("a screenshot is at most %d bytes; this one is %d: %w", maxScreenshotBytes, len(raw), errScreenshotTooLarge)
	}
	ext, ok := imageExtension(raw)
	if !ok {
		return screenshotBytes{}, fmt.Errorf("the screenshot is not a png, jpeg, webp or gif image")
	}
	return screenshotBytes{raw: raw, ext: ext}, nil
}

func imageExtension(raw []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(raw, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return "png", true
	case bytes.HasPrefix(raw, []byte{0xff, 0xd8, 0xff}):
		return "jpg", true
	case bytes.HasPrefix(raw, []byte("GIF87a")) || bytes.HasPrefix(raw, []byte("GIF89a")):
		return "gif", true
	case len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP":
		return "webp", true
	}
	return "", false
}

// storeScreenshot writes one validated image under the design's .screenshots/
// named by its comment id, and returns both names of the file: the relative
// path comments.json carries and the absolute path a rollback removes. One
// helper owns the layout, so the two names cannot drift apart. The write is
// temp+rename like the comments file: a reader never meets half an image.
func (s *Server) storeScreenshot(slug, id string, shot screenshotBytes) (string, string, error) {
	dir := filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), slug, ".screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	name := id + "." + shot.ext
	temp, err := os.CreateTemp(dir, ".shot-*")
	if err != nil {
		return "", "", err
	}
	tmp := temp.Name()
	if _, err := temp.Write(shot.raw); err != nil {
		_ = temp.Close()
		_ = os.Remove(tmp)
		return "", "", err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", "", err
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		_ = os.Remove(tmp)
		return "", "", err
	}
	return ".screenshots/" + name, filepath.Join(dir, name), nil
}
