package graph

// UserProfile represents the signed-in Microsoft account from /me.
type UserProfile struct {
	ID                string `json:"id,omitempty"`
	DisplayName       string `json:"displayName,omitempty"`
	Mail              string `json:"mail,omitempty"`
	UserPrincipalName string `json:"userPrincipalName,omitempty"`
}

// DateTimeTimeZone mirrors Microsoft Graph dateTimeTimeZone.
type DateTimeTimeZone struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone"`
}

// ItemBody mirrors Microsoft Graph itemBody.
type ItemBody struct {
	Content     string `json:"content"`
	ContentType string `json:"contentType"`
}

// RecurrencePattern mirrors Microsoft Graph recurrencePattern.
type RecurrencePattern struct {
	Type           string   `json:"type,omitempty"`
	Interval       int      `json:"interval,omitempty"`
	Month          int      `json:"month,omitempty"`
	DayOfMonth     int      `json:"dayOfMonth,omitempty"`
	DaysOfWeek     []string `json:"daysOfWeek,omitempty"`
	FirstDayOfWeek string   `json:"firstDayOfWeek,omitempty"`
	Index          string   `json:"index,omitempty"`
}

// RecurrenceRange mirrors Microsoft Graph recurrenceRange.
type RecurrenceRange struct {
	Type                string `json:"type,omitempty"`
	StartDate           string `json:"startDate,omitempty"`
	EndDate             string `json:"endDate,omitempty"`
	RecurrenceTimeZone  string `json:"recurrenceTimeZone,omitempty"`
	NumberOfOccurrences int    `json:"numberOfOccurrences,omitempty"`
}

// PatternedRecurrence mirrors Microsoft Graph patternedRecurrence.
type PatternedRecurrence struct {
	Pattern *RecurrencePattern `json:"pattern,omitempty"`
	Range   *RecurrenceRange   `json:"range,omitempty"`
}

// ChecklistItem represents a subtask under a todoTask.
type ChecklistItem struct {
	ID              string `json:"id"`
	DisplayName     string `json:"displayName"`
	IsChecked       bool   `json:"isChecked"`
	CreatedDateTime string `json:"createdDateTime,omitempty"`
	CheckedDateTime string `json:"checkedDateTime,omitempty"`
}

// LinkedResource represents an external linked item (e.g. flagged email).
type LinkedResource struct {
	ID              string `json:"id"`
	ApplicationName string `json:"applicationName,omitempty"`
	DisplayName     string `json:"displayName,omitempty"`
	ExternalID      string `json:"externalId,omitempty"`
	WebURL          string `json:"webUrl,omitempty"`
}

// AttachmentMeta stores file attachment metadata without downloading binary content.
type AttachmentMeta struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	ContentType          string `json:"contentType,omitempty"`
	Size                 int64  `json:"size,omitempty"`
	LastModifiedDateTime string `json:"lastModifiedDateTime,omitempty"`
}

// TodoTaskList represents a Microsoft To Do task list.
type TodoTaskList struct {
	ID                string `json:"id"`
	DisplayName       string `json:"displayName"`
	IsOwner           bool   `json:"isOwner"`
	IsShared          bool   `json:"isShared"`
	WellknownListName string `json:"wellknownListName,omitempty"`
}

// TodoTask represents a Microsoft To Do task enriched with sub-collections.
type TodoTask struct {
	ID                       string               `json:"id"`
	Title                    string               `json:"title"`
	Status                   string               `json:"status"`
	Importance               string               `json:"importance"`
	IsReminderOn             bool                 `json:"isReminderOn"`
	HasAttachments           bool                 `json:"hasAttachments"`
	Categories               []string             `json:"categories,omitempty"`
	Body                     *ItemBody            `json:"body,omitempty"`
	CreatedDateTime          string               `json:"createdDateTime,omitempty"`
	LastModifiedDateTime     string               `json:"lastModifiedDateTime,omitempty"`
	BodyLastModifiedDateTime string               `json:"bodyLastModifiedDateTime,omitempty"`
	StartDateTime            *DateTimeTimeZone    `json:"startDateTime,omitempty"`
	DueDateTime              *DateTimeTimeZone    `json:"dueDateTime,omitempty"`
	ReminderDateTime         *DateTimeTimeZone    `json:"reminderDateTime,omitempty"`
	CompletedDateTime        *DateTimeTimeZone    `json:"completedDateTime,omitempty"`
	Recurrence               *PatternedRecurrence `json:"recurrence,omitempty"`
	ChecklistItems           []ChecklistItem      `json:"checklistItems,omitempty"`
	LinkedResources          []LinkedResource     `json:"linkedResources,omitempty"`
	Attachments              []AttachmentMeta     `json:"attachments,omitempty"`
}

// ExportedList pairs a task list with its fetched tasks.
type ExportedList struct {
	TodoTaskList
	Tasks []TodoTask `json:"tasks"`
}

// SyncWarning captures non-fatal errors encountered while enriching task sub-resources.
type SyncWarning struct {
	ListID    string `json:"listId"`
	ListName  string `json:"listName"`
	TaskID    string `json:"taskId"`
	TaskTitle string `json:"taskTitle"`
	Resource  string `json:"resource"`
	Message   string `json:"message"`
}

// ProgressEvent reports real-time fetch progress to the UI via SSE.
type ProgressEvent struct {
	Phase       string `json:"phase"`
	Message     string `json:"message"`
	Completed   int    `json:"completed"`
	Total       int    `json:"total"`
	ListsSynced int    `json:"listsSynced"`
	TasksSynced int    `json:"tasksSynced"`
}
