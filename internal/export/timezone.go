package export

import (
	"strings"
	"time"

	"todo-migrate/internal/graph"
)

// FormatLocationLabel returns a clean human-readable identifier for loc.
// On Windows where time.Local.String() is "Local", it returns e.g. "UTC+08:00".
func FormatLocationLabel(loc *time.Location, ref time.Time) string {
	if loc == nil {
		loc = time.Local
	}
	name := loc.String()
	if name != "" && name != "Local" && name != "UTC" {
		return name
	}
	if name == "UTC" {
		return "UTC"
	}
	if ref.IsZero() {
		ref = time.Now()
	}
	return "UTC" + ref.In(loc).Format("-07:00")
}

// ConvertISOToLocation converts an RFC3339/RFC3339Nano timestamp into loc while
// preserving original sub-second fractional digits. Unparseable values are returned as-is.
func ConvertISOToLocation(raw string, loc *time.Location) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if loc == nil {
		loc = time.Local
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, err = time.Parse(time.RFC3339, s)
		if err != nil {
			return raw
		}
	}
	return t.In(loc).Format(time.RFC3339Nano)
}

// ConvertDTTZToLocation returns a copy of dt converted into loc while preserving
// fractional digit precision. Unknown or unparseable timezones are left unchanged.
func ConvertDTTZToLocation(dt *graph.DateTimeTimeZone, loc *time.Location) *graph.DateTimeTimeZone {
	if dt == nil {
		return nil
	}
	if loc == nil {
		loc = time.Local
	}
	cp := *dt
	raw := strings.TrimSpace(cp.DateTime)
	if raw == "" || len(raw) == 10 {
		return &cp
	}

	// If DateTime itself carries an RFC3339 zone suffix (e.g. Z or +08:00), honor it directly.
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		frac := extractFractionalDigits(raw)
		converted := parsed.In(loc)
		cp.DateTime = formatWallTime(converted, frac)
		cp.TimeZone = FormatLocationLabel(loc, converted)
		return &cp
	}

	srcLoc, ok := resolveGraphLocation(cp.TimeZone)
	if !ok {
		return &cp
	}

	base, frac := splitBaseAndFraction(raw)
	parsed, err := time.ParseInLocation("2006-01-02T15:04:05", base, srcLoc)
	if err != nil {
		return &cp
	}
	converted := parsed.In(loc)
	cp.DateTime = formatWallTime(converted, frac)
	cp.TimeZone = FormatLocationLabel(loc, converted)
	return &cp
}

// NormalizeBundleTimezone deep-copies list/task timestamps in bundle and converts them to loc.
func NormalizeBundleTimezone(bundle ExportBundle, loc *time.Location) ExportBundle {
	if loc == nil {
		loc = time.Local
	}
	if !bundle.ExportedAt.IsZero() {
		bundle.ExportedAt = bundle.ExportedAt.In(loc)
	}
	bundle.Timezone = FormatLocationLabel(loc, bundle.ExportedAt)

	lists := make([]graph.ExportedList, len(bundle.Lists))
	for i, l := range bundle.Lists {
		lCopy := l
		tasks := make([]graph.TodoTask, len(l.Tasks))
		for j, t := range l.Tasks {
			tCopy := t
			tCopy.CreatedDateTime = ConvertISOToLocation(t.CreatedDateTime, loc)
			tCopy.LastModifiedDateTime = ConvertISOToLocation(t.LastModifiedDateTime, loc)
			tCopy.BodyLastModifiedDateTime = ConvertISOToLocation(t.BodyLastModifiedDateTime, loc)

			tCopy.StartDateTime = ConvertDTTZToLocation(t.StartDateTime, loc)
			tCopy.DueDateTime = ConvertDTTZToLocation(t.DueDateTime, loc)
			tCopy.ReminderDateTime = ConvertDTTZToLocation(t.ReminderDateTime, loc)
			tCopy.CompletedDateTime = ConvertDTTZToLocation(t.CompletedDateTime, loc)

			if len(t.ChecklistItems) > 0 {
				items := make([]graph.ChecklistItem, len(t.ChecklistItems))
				for k, c := range t.ChecklistItems {
					c.CreatedDateTime = ConvertISOToLocation(c.CreatedDateTime, loc)
					c.CheckedDateTime = ConvertISOToLocation(c.CheckedDateTime, loc)
					items[k] = c
				}
				tCopy.ChecklistItems = items
			}
			if len(t.Attachments) > 0 {
				atts := make([]graph.AttachmentMeta, len(t.Attachments))
				for k, a := range t.Attachments {
					a.LastModifiedDateTime = ConvertISOToLocation(a.LastModifiedDateTime, loc)
					atts[k] = a
				}
				tCopy.Attachments = atts
			}
			if t.Recurrence != nil {
				recCopy := *t.Recurrence
				if t.Recurrence.Range != nil {
					rangeCopy := *t.Recurrence.Range
					if strings.EqualFold(strings.TrimSpace(rangeCopy.RecurrenceTimeZone), "UTC") {
						rangeCopy.RecurrenceTimeZone = bundle.Timezone
					}
					recCopy.Range = &rangeCopy
				}
				tCopy.Recurrence = &recCopy
			}
			tasks[j] = tCopy
		}
		lCopy.Tasks = tasks
		lists[i] = lCopy
	}
	bundle.Lists = lists
	return bundle
}

func resolveGraphLocation(tz string) (*time.Location, bool) {
	t := strings.TrimSpace(tz)
	if t == "" || strings.EqualFold(t, "UTC") {
		return time.UTC, true
	}
	loc, err := time.LoadLocation(t)
	if err != nil {
		return nil, false
	}
	return loc, true
}

func splitBaseAndFraction(raw string) (base, frac string) {
	if idx := strings.IndexByte(raw, '.'); idx >= 0 {
		return raw[:idx], raw[idx+1:]
	}
	return raw, ""
}

func extractFractionalDigits(rfc3339 string) string {
	dot := strings.IndexByte(rfc3339, '.')
	if dot < 0 {
		return ""
	}
	rest := rfc3339[dot+1:]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	return rest[:end]
}

func formatWallTime(t time.Time, frac string) string {
	out := t.Format("2006-01-02T15:04:05")
	if frac != "" {
		return out + "." + frac
	}
	return out
}
