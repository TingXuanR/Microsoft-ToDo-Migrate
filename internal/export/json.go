package export

import (
	"encoding/json"
	"io"
)

// WriteJSON encodes bundle as indented UTF-8 JSON without HTML-escaping <, >, or &.
func WriteJSON(w io.Writer, bundle ExportBundle) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(bundle)
}
