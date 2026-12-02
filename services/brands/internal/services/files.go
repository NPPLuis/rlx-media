package services

import (
	"bytes"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxFilenameBytes = 255

// SanitizeFilename keeps the last path element of a client filename, without
// control characters and at most 255 bytes long. The name is only shown and
// offered on download; files are stored under generated keys.
func SanitizeFilename(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	if len(name) <= maxFilenameBytes {
		return name
	}
	// Cut on a rune boundary, keeping the extension when it is short.
	ext := filepath.Ext(name)
	if len(ext) > 16 {
		ext = ""
	}
	base := name[:len(name)-len(ext)]
	limit := maxFilenameBytes - len(ext)
	for len(base) > limit {
		_, size := utf8.DecodeLastRuneInString(base)
		base = base[:len(base)-size]
	}
	return base + ext
}

// SniffContentType names the type of a file from its first bytes. When the
// content says nothing more than "binary", the extension decides.
func SniffContentType(head []byte, filename string) string {
	if isSVG(head) {
		return "image/svg+xml"
	}
	sniffed := http.DetectContentType(head)
	if sniffed == "application/octet-stream" {
		if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(filename))); byExt != "" {
			return byExt
		}
	}
	return sniffed
}

// logoTypes are the image types accepted as a logo.
var logoTypes = map[string]bool{
	"image/png":     true,
	"image/jpeg":    true,
	"image/webp":    true,
	"image/svg+xml": true,
}

// LogoContentType returns the image type of a logo, judged by its content,
// and false when it is not a PNG, JPEG, WebP or SVG image.
func LogoContentType(head []byte) (string, bool) {
	if isSVG(head) {
		return "image/svg+xml", true
	}
	t := http.DetectContentType(head)
	return t, logoTypes[t]
}

// isSVG reports whether the content is an XML document with an <svg> root.
// It skips a byte order mark, an XML declaration, comments and a doctype.
func isSVG(head []byte) bool {
	b := bytes.TrimPrefix(head, []byte("\xef\xbb\xbf"))
	for {
		b = bytes.TrimLeft(b, " \t\r\n")
		switch {
		case bytes.HasPrefix(b, []byte("<?")):
			b = after(b, "?>")
		case bytes.HasPrefix(b, []byte("<!--")):
			b = after(b, "-->")
		case bytes.HasPrefix(b, []byte("<!")):
			b = after(b, ">")
		default:
			if len(b) < 5 || !bytes.EqualFold(b[:4], []byte("<svg")) {
				return false
			}
			switch b[4] {
			case ' ', '\t', '\r', '\n', '>', '/':
				return true
			}
			return false
		}
		if b == nil {
			return false
		}
	}
}

func after(b []byte, sep string) []byte {
	i := bytes.Index(b, []byte(sep))
	if i < 0 {
		return nil
	}
	return b[i+len(sep):]
}
