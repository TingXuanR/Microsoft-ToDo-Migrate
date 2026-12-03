package export

import (
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
	"time"

	"todo-migrate/internal/graph"
)

var (
	reIgnoredHead   = regexp.MustCompile(`(?is)<head[^>]*>.*?</head>`)
	reIgnoredStyle  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reIgnoredScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reBreakTag      = regexp.MustCompile(`(?i)<br\s*/?>`)
	reListItemOpen  = regexp.MustCompile(`(?i)<li[^>]*>`)
	reBlockClose    = regexp.MustCompile(`(?i)</(p|div|li|tr|h[1-6])>`)
	reAnyTag        = regexp.MustCompile(`<[^>]+>`)
	reMultiNewline  = regexp.MustCompile(`\n{3,}`)
)

var csvHeaders = []string{
	"list_name",
	"list_type",
	"title",
	"status",
	"importance",
	"categories",
	"due_date",
	"reminder_datetime",
	"recurrence",
	"body",
	"checklist_items",
	"checklist_progress",
	"linked_resources",
	"attachments",
	"created_at",
	"completed_at",
	"last_modified_at",
	"task_id",
}

// WriteCSV writes bundle as an Excel-compatible UTF-8 BOM CSV stream.
func WriteCSV(w io.Writer, bundle ExportBundle) error {
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeaders); err != nil {
		return err
	}

	for _, list := range bundle.Lists {
		lType := listType(list.WellknownListName)
		for _, task := range list.Tasks {
			checklistLines, checklistProgress := FormatChecklist(task.ChecklistItems)
			row := []string{
				list.DisplayName,
				lType,
				task.Title,
				task.Status,
				task.Importance,
				strings.Join(task.Categories, "; "),
				FormatDateTimeZone(task.DueDateTime, true),
				FormatReminder(task.IsReminderOn, task.ReminderDateTime),
				FormatRecurrence(task.Recurrence),
				CleanBodyText(task.Body),
				checklistLines,
				checklistProgress,
				FormatLinkedResources(task.LinkedResources),
				FormatAttachments(task.Attachments),
				FormatISODateTime(task.CreatedDateTime),
				FormatDateTimeZone(task.CompletedDateTime, false),
				FormatISODateTime(task.LastModifiedDateTime),
				task.ID,
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		}
	}

	cw.Flush()
	return cw.Error()
}

func listType(wellknown string) string {
	if wellknown == "" || wellknown == "none" {
		return "custom"
	}
	return wellknown
}

// CleanBodyText converts HTML or plain-text task bodies into clean readable text.
func CleanBodyText(body *graph.ItemBody) string {
	if body == nil || strings.TrimSpace(body.Content) == "" {
		return ""
	}
	text := body.Content
	if strings.EqualFold(body.ContentType, "html") {
		text = reIgnoredHead.ReplaceAllString(text, "")
		text = reIgnoredStyle.ReplaceAllString(text, "")
		text = reIgnoredScript.ReplaceAllString(text, "")
		text = reBreakTag.ReplaceAllString(text, "\n")
		text = reListItemOpen.ReplaceAllString(text, "- ")
		text = reBlockClose.ReplaceAllString(text, "\n")
		text = reAnyTag.ReplaceAllString(text, "")
		text = html.UnescapeString(text)
	}
	text = strings.ReplaceAll(text, "\u00a0", " ")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	text = strings.Join(lines, "\n")
	text = reMultiNewline.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}

// FormatDateTimeZone formats a Graph dateTimeTimeZone into a clean Excel-friendly date or datetime string.
func FormatDateTimeZone(dt *graph.DateTimeTimeZone, preferDateOnly bool) string {
	if dt == nil || strings.TrimSpace(dt.DateTime) == "" {
		return ""
	}
	raw := strings.TrimSpace(dt.DateTime)
	if len(raw) == 10 {
		return raw
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		if preferDateOnly && t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 {
			return t.Format("2006-01-02")
		}
		return t.Format("2006-01-02 15:04:05")
	}
	base, _ := splitBaseAndFraction(raw)
	if idx := strings.IndexByte(base, 'T'); idx == 10 && len(base) >= 19 {
		datePart := base[:10]
		timePart := base[11:19]
		if preferDateOnly && timePart == "00:00:00" {
			return datePart
		}
		return datePart + " " + timePart
	}
	return raw
}

// FormatISODateTime formats an RFC3339 timestamp into an Excel-friendly YYYY-MM-DD HH:MM:SS string.
func FormatISODateTime(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.Format("2006-01-02 15:04:05")
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Format("2006-01-02 15:04:05")
	}
	base, _ := splitBaseAndFraction(s)
	if len(base) >= 19 && base[10] == 'T' {
		return base[:10] + " " + base[11:19]
	}
	return s
}

// FormatReminder formats reminder date/time when reminder is enabled.
func FormatReminder(isOn bool, dt *graph.DateTimeTimeZone) string {
	if !isOn && (dt == nil || dt.DateTime == "") {
		return ""
	}
	if dt == nil || dt.DateTime == "" {
		return "on"
	}
	return FormatDateTimeZone(dt, false)
}

// FormatRecurrence returns a concise human-readable summary of a PatternedRecurrence.
func FormatRecurrence(r *graph.PatternedRecurrence) string {
	if r == nil || r.Pattern == nil || r.Pattern.Type == "" {
		return ""
	}
	p := r.Pattern
	var parts []string
	if p.Interval > 0 {
		parts = append(parts, fmt.Sprintf("every %d", p.Interval))
	}
	if len(p.DaysOfWeek) > 0 {
		parts = append(parts, "days="+strings.Join(p.DaysOfWeek, ","))
	}
	if p.DayOfMonth > 0 {
		parts = append(parts, fmt.Sprintf("day=%d", p.DayOfMonth))
	}
	if p.Month > 0 {
		parts = append(parts, fmt.Sprintf("month=%d", p.Month))
	}
	if p.Index != "" {
		parts = append(parts, "index="+p.Index)
	}

	summary := p.Type
	if len(parts) > 0 {
		summary += " (" + strings.Join(parts, ", ") + ")"
	}
	if r.Range != nil {
		var rParts []string
		if r.Range.StartDate != "" {
			rParts = append(rParts, "from "+r.Range.StartDate)
		}
		if r.Range.EndDate != "" && r.Range.EndDate != "0001-01-01" {
			rParts = append(rParts, "until "+r.Range.EndDate)
		}
		if r.Range.NumberOfOccurrences > 0 {
			rParts = append(rParts, fmt.Sprintf("%d times", r.Range.NumberOfOccurrences))
		}
		if len(rParts) > 0 {
			summary += "; " + strings.Join(rParts, ", ")
		}
	}
	return summary
}

// FormatChecklist formats subtasks as multi-line checkboxes and returns progress ("done/total").
func FormatChecklist(items []graph.ChecklistItem) (lines string, progress string) {
	if len(items) == 0 {
		return "", ""
	}
	done := 0
	out := make([]string, 0, len(items))
	for _, it := range items {
		mark := "[ ]"
		if it.IsChecked {
			mark = "[x]"
			done++
		}
		out = append(out, mark+" "+it.DisplayName)
	}
	return strings.Join(out, "\n"), fmt.Sprintf("%d/%d", done, len(items))
}

// FormatLinkedResources formats linked external items into readable lines.
func FormatLinkedResources(items []graph.LinkedResource) string {
	if len(items) == 0 {
		return ""
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		label := it.DisplayName
		if label == "" {
			label = it.ApplicationName
		}
		if label == "" {
			label = it.ID
		}
		if it.WebURL != "" {
			out = append(out, fmt.Sprintf("%s (%s)", label, it.WebURL))
		} else {
			out = append(out, label)
		}
	}
	return strings.Join(out, "\n")
}

// FormatAttachments formats file attachment metadata without binary download.
func FormatAttachments(items []graph.AttachmentMeta) string {
	if len(items) == 0 {
		return ""
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it.Size > 0 {
			out = append(out, fmt.Sprintf("%s (%s)", it.Name, humanByteSize(it.Size)))
		} else {
			out = append(out, it.Name)
		}
	}
	return strings.Join(out, "\n")
}

func humanByteSize(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
