package export

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"todo-migrate/internal/auth"
	"todo-migrate/internal/graph"
)

func sampleBundle() ExportBundle {
	lists := []graph.ExportedList{
		{
			TodoTaskList: graph.TodoTaskList{
				ID:                "l1",
				DisplayName:       "工作/重要:2026*",
				WellknownListName: "defaultList",
			},
			Tasks: []graph.TodoTask{
				{
					ID:         "t1",
					Title:      "季度汇报",
					Status:     "notStarted",
					Importance: "high",
					Categories: []string{"工作", "紧急"},
					Body: &graph.ItemBody{
						ContentType: "html",
						Content:     "<head><style>p{color:red}</style></head><div>Hello &amp; World</div><div>Line 2</div>",
					},
					DueDateTime:      &graph.DateTimeTimeZone{DateTime: "2027-08-14T16:00:00.0000000", TimeZone: "UTC"},
					IsReminderOn:     true,
					ReminderDateTime: &graph.DateTimeTimeZone{DateTime: "2027-06-15T02:08:00.0000000", TimeZone: "UTC"},
					Recurrence: &graph.PatternedRecurrence{
						Pattern: &graph.RecurrencePattern{Type: "weekly", Interval: 1, DaysOfWeek: []string{"monday", "friday"}},
						Range:   &graph.RecurrenceRange{Type: "noEnd", StartDate: "2026-01-01", EndDate: "0001-01-01", RecurrenceTimeZone: "UTC"},
					},
					ChecklistItems: []graph.ChecklistItem{
						{ID: "c1", DisplayName: "准备数据", IsChecked: true, CreatedDateTime: "2026-12-01T01:02:03.1234567Z"},
						{ID: "c2", DisplayName: "发送邮件", IsChecked: false},
					},
					LinkedResources: []graph.LinkedResource{
						{ID: "r1", DisplayName: "源邮件", WebURL: "https://outlook.live.com/mail/1"},
					},
					HasAttachments: true,
					Attachments: []graph.AttachmentMeta{
						{ID: "a1", Name: "report.pdf", Size: 2048, LastModifiedDateTime: "2026-12-01T02:00:00Z"},
					},
					CreatedDateTime:      "2026-12-01T08:00:00.2905681Z",
					LastModifiedDateTime: "2026-12-02T09:00:00Z",
				},
				{
					ID:                "t2",
					Title:             "已完成任务",
					Status:            "completed",
					Importance:        "normal",
					CompletedDateTime: &graph.DateTimeTimeZone{DateTime: "2026-12-01T18:00:00.0000000", TimeZone: "UTC"},
				},
			},
		},
		{
			TodoTaskList: graph.TodoTaskList{
				ID:          "l2",
				DisplayName: "工作/重要:2026*", // Intentional duplicate sanitized name
			},
			Tasks: []graph.TodoTask{
				{ID: "t3", Title: "第二清单任务", Status: "notStarted", Importance: "low"},
			},
		},
	}
	east8 := time.FixedZone("UTC+08:00", 8*3600)
	return BuildBundleInLocation(
		auth.UserInfo{DisplayName: "测试用户", Email: "user@example.com"},
		lists,
		[]graph.SyncWarning{{ListID: "l2", TaskID: "t3", Resource: "linkedResources", Message: "404"}},
		time.Date(2026, 12, 2, 16, 0, 0, 0, time.UTC),
		east8,
	)
}

func TestFilterBundle(t *testing.T) {
	b := sampleBundle()
	if b.Summary.ListCount != 2 || b.Summary.TaskCount != 3 || b.Summary.CompletedCount != 1 || b.Summary.ChecklistItemCount != 2 {
		t.Fatalf("unexpected summary: %+v", b.Summary)
	}

	if b.Timezone != "UTC+08:00" {
		t.Fatalf("expected bundle.Timezone UTC+08:00, got %q", b.Timezone)
	}
	filtered := FilterBundle(b, FilterOptions{
		ListIDs:          map[string]bool{"l1": true},
		IncludeCompleted: false,
	})
	if filtered.Timezone != "UTC+08:00" {
		t.Fatalf("expected filtered.Timezone UTC+08:00, got %q", filtered.Timezone)
	}
	if filtered.Summary.ListCount != 1 || filtered.Summary.TaskCount != 1 || filtered.Summary.CompletedCount != 0 || filtered.Summary.WarningCount != 0 {
		t.Fatalf("unexpected filtered summary: %+v", filtered.Summary)
	}
	if filtered.Lists[0].Tasks[0].ID != "t1" {
		t.Fatalf("expected only t1, got %+v", filtered.Lists[0].Tasks)
	}
}

func TestWriteJSONPreservesHTMLAndFields(t *testing.T) {
	b := sampleBundle()
	var buf bytes.Buffer
	if err := WriteJSON(&buf, b); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, `\u003c`) {
		t.Fatalf("expected unescaped HTML in JSON output")
	}
	var decoded ExportBundle
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	t1 := decoded.Lists[0].Tasks[0]
	if t1.Attachments[0].Name != "report.pdf" || len(t1.ChecklistItems) != 2 {
		t.Fatalf("round-trip lost fields: %+v", t1)
	}
	if t1.CreatedDateTime != "2026-12-01T16:00:00.2905681+08:00" {
		t.Fatalf("CreatedDateTime conversion mismatch: got %q", t1.CreatedDateTime)
	}
	if t1.DueDateTime.DateTime != "2027-08-15T00:00:00.0000000" || t1.DueDateTime.TimeZone != "UTC+08:00" {
		t.Fatalf("DueDateTime conversion mismatch: %+v", t1.DueDateTime)
	}
	if t1.ChecklistItems[0].CreatedDateTime != "2026-12-01T09:02:03.1234567+08:00" {
		t.Fatalf("ChecklistItem timestamp mismatch: %q", t1.ChecklistItems[0].CreatedDateTime)
	}
	if t1.Recurrence.Range.RecurrenceTimeZone != "UTC+08:00" {
		t.Fatalf("RecurrenceTimeZone mismatch: %q", t1.Recurrence.Range.RecurrenceTimeZone)
	}
}

func TestWriteCSVBOMAndFormatting(t *testing.T) {
	b := sampleBundle()
	var buf bytes.Buffer
	if err := WriteCSV(&buf, b); err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}
	raw := buf.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("missing UTF-8 BOM prefix")
	}

	cr := csv.NewReader(bytes.NewReader(raw[3:]))
	records, err := cr.ReadAll()
	if err != nil {
		t.Fatalf("CSV parse failed: %v", err)
	}
	if len(records) != 4 { // 1 header + 3 tasks
		t.Fatalf("expected 4 CSV rows, got %d", len(records))
	}

	row := records[1]
	// columns: 0 list_name, 1 list_type, 2 title, ..., 6 due_date, 7 reminder, 8 recurrence, 9 body, 10 checklist, 11 progress, 12 linked, 13 attachments, 14 created_at, 15 completed_at, 16 last_modified_at
	if row[1] != "defaultList" || row[2] != "季度汇报" {
		t.Fatalf("unexpected basic columns: %v", row[:4])
	}
	if row[6] != "2027-08-15" {
		t.Fatalf("due_date = %q, want 2027-08-15", row[6])
	}
	if row[7] != "2027-06-15 10:08:00" {
		t.Fatalf("reminder_datetime = %q, want 2027-06-15 10:08:00", row[7])
	}
	if !strings.Contains(row[8], "weekly") || !strings.Contains(row[8], "monday,friday") || strings.Contains(row[8], "0001-01-01") {
		t.Fatalf("unexpected recurrence summary: %q", row[8])
	}
	if row[9] != "Hello & World\nLine 2" {
		t.Fatalf("CleanBodyText mismatch: got %q", row[9])
	}
	if row[10] != "[x] 准备数据\n[ ] 发送邮件" || row[11] != "1/2" {
		t.Fatalf("checklist mismatch: lines=%q progress=%q", row[10], row[11])
	}
	if row[13] != "report.pdf (2.0 KB)" {
		t.Fatalf("attachments mismatch: got %q", row[13])
	}
	if row[14] != "2026-12-01 16:00:00" || row[16] != "2026-12-02 17:00:00" {
		t.Fatalf("created/modified mismatch: created=%q modified=%q", row[14], row[16])
	}
	row2 := records[2]
	if row2[15] != "2026-12-02 02:00:00" {
		t.Fatalf("completed_at = %q, want 2026-12-02 02:00:00", row2[15])
	}
}

func TestWriteZIPStructureAndSanitizedNames(t *testing.T) {
	b := sampleBundle()
	var buf bytes.Buffer
	if err := WriteZIP(&buf, b); err != nil {
		t.Fatalf("WriteZIP failed: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader failed: %v", err)
	}
	names := make(map[string]bool)
	for _, f := range zr.File {
		names[f.Name] = true
	}
	expected := []string{
		"todo-full.json",
		"todo-all-tasks.csv",
		"lists/工作_重要_2026_.csv",
		"lists/工作_重要_2026__2.csv",
	}
	for _, want := range expected {
		if !names[want] {
			t.Fatalf("missing zip entry %q; got %v", want, names)
		}
	}
	if SanitizeFilename("CON") != "_CON" {
		t.Fatalf("expected Windows reserved name protection")
	}
}
