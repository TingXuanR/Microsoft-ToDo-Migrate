package export

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
	"unicode"

	"todo-migrate/internal/graph"
)

var windowsReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// WriteZIP writes a ZIP archive containing todo-full.json, todo-all-tasks.csv,
// and per-list CSV files under lists/.
func WriteZIP(w io.Writer, bundle ExportBundle) error {
	zw := zip.NewWriter(w)

	jsonEntry, err := zw.Create("todo-full.json")
	if err != nil {
		return err
	}
	if err := WriteJSON(jsonEntry, bundle); err != nil {
		return err
	}

	allCSVEntry, err := zw.Create("todo-all-tasks.csv")
	if err != nil {
		return err
	}
	if err := WriteCSV(allCSVEntry, bundle); err != nil {
		return err
	}

	usedNames := make(map[string]int, len(bundle.Lists))
	for _, list := range bundle.Lists {
		base := SanitizeFilename(list.DisplayName)
		key := strings.ToLower(base)
		count := usedNames[key] + 1
		usedNames[key] = count
		if count > 1 {
			base = fmt.Sprintf("%s_%d", base, count)
		}

		entry, err := zw.Create("lists/" + base + ".csv")
		if err != nil {
			return err
		}
		single := ExportBundle{
			SchemaVersion: bundle.SchemaVersion,
			Source:        bundle.Source,
			ExportedAt:    bundle.ExportedAt,
			Account:       bundle.Account,
			Lists:         []graph.ExportedList{list},
		}
		if err := WriteCSV(entry, single); err != nil {
			return err
		}
	}

	return zw.Close()
}

// SanitizeFilename produces a safe cross-platform/Windows filename segment.
func SanitizeFilename(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	cleaned := strings.Trim(b.String(), ". ")
	if cleaned == "" {
		cleaned = "untitled"
	}
	if windowsReservedNames[strings.ToUpper(cleaned)] {
		cleaned = "_" + cleaned
	}
	return cleaned
}
