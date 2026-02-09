package format

import (
	"encoding/json"
	"io"
)

// JSONFormatter writes data as pretty-printed JSON.
type JSONFormatter struct{}

func (f *JSONFormatter) FormatPages(w io.Writer, pages []PageRow) error {
	return writeJSON(w, map[string]any{"results": pages, "size": len(pages)})
}

func (f *JSONFormatter) FormatRichPages(w io.Writer, pages []RichPageRow) error {
	return writeJSON(w, map[string]any{"results": pages, "size": len(pages)})
}

func (f *JSONFormatter) FormatPage(w io.Writer, page PageDetail) error {
	return writeJSON(w, page)
}

func (f *JSONFormatter) FormatSpaces(w io.Writer, spaces []SpaceRow) error {
	return writeJSON(w, map[string]any{"results": spaces, "size": len(spaces)})
}

func (f *JSONFormatter) FormatSpace(w io.Writer, space SpaceDetail) error {
	return writeJSON(w, space)
}

func (f *JSONFormatter) FormatSearch(w io.Writer, results []SearchRow, totalSize int) error {
	return writeJSON(w, map[string]any{"results": results, "totalSize": totalSize, "size": len(results)})
}

func (f *JSONFormatter) FormatMessage(w io.Writer, msg string) error {
	return writeJSON(w, map[string]string{"message": msg})
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
