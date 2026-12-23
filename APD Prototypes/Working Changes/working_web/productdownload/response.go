// Package productdownload writes streamed catalog product responses.
package productdownload

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
)

// Write streams file as a browser attachment.
func Write(writer http.ResponseWriter, file download.File) error {
	file.Name = filename(file.Name)
	file.ContentType = contentType(file.Name)
	return write(writer, file, "attachment")
}

// WriteInlinePDF streams a PDF for browser display rather than download.
func WriteInlinePDF(writer http.ResponseWriter, file download.File) error {
	file.Name = filename(file.Name)
	file.ContentType = "application/pdf"
	return write(writer, file, "inline")
}

func write(writer http.ResponseWriter, file download.File, disposition string) error {
	writer.Header().Set("Content-Type", file.ContentType)
	writer.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
	if file.ContentLength >= 0 {
		writer.Header().Set("Content-Length", fmt.Sprintf("%d", file.ContentLength))
	}
	_, err := io.Copy(writer, file.Body)
	return err
}

func contentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return "application/pdf"
	case ".epub":
		return "application/epub+zip"
	default:
		return "application/octet-stream"
	}
}

func filename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		return "download"
	}
	return name
}
