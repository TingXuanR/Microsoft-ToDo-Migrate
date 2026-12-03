package export

import (
	"time"
	"todo-migrate/internal/auth"
	"todo-migrate/internal/graph"
)

// SummaryStats aggregates counts across an ExportBundle.
type SummaryStats struct {
	ListCount          int `json:"listCount"`
	TaskCount          int `json:"taskCount"`
	CompletedCount     int `json:"completedCount"`
	ActiveCount        int `json:"activeCount"`
	ChecklistItemCount int `json:"checklistItemCount"`
	WarningCount       int `json:"warningCount"`
}

// ExportBundle is the unified export snapshot for both JSON and CSV generators.
type ExportBundle struct {
	SchemaVersion string               `json:"schemaVersion"`
	Source        string               `json:"source"`
	Timezone      string               `json:"timezone,omitempty"`
	ExportedAt    time.Time            `json:"exportedAt"`
	Account       auth.UserInfo        `json:"account"`
	Summary       SummaryStats         `json:"summary"`
	Warnings      []graph.SyncWarning  `json:"warnings,omitempty"`
	Lists         []graph.ExportedList `json:"lists"`
}

// FilterOptions narrows an ExportBundle when downloading filtered exports.
type FilterOptions struct {
	ListIDs          map[string]bool
	IncludeCompleted bool
}

// BuildBundle constructs an ExportBundle normalized to the system local timezone.
func BuildBundle(account auth.UserInfo, lists []graph.ExportedList, warnings []graph.SyncWarning, exportedAt time.Time) ExportBundle {
	return BuildBundleInLocation(account, lists, warnings, exportedAt, time.Local)
}

// BuildBundleInLocation constructs an ExportBundle normalized to loc and computes its Summary.
func BuildBundleInLocation(account auth.UserInfo, lists []graph.ExportedList, warnings []graph.SyncWarning, exportedAt time.Time, loc *time.Location) ExportBundle {
	if lists == nil {
		lists = []graph.ExportedList{}
	}
	b := ExportBundle{
		SchemaVersion: "1.0",
		Source:        "microsoft-todo",
		ExportedAt:    exportedAt,
		Account:       account,
		Warnings:      warnings,
		Lists:         lists,
	}
	b = NormalizeBundleTimezone(b, loc)
	b.Summary = computeSummary(b.Lists, b.Warnings)
	return b
}

// FilterBundle returns a filtered copy of bundle with recomputed Summary.
func FilterBundle(bundle ExportBundle, opts FilterOptions) ExportBundle {
	filteredLists := make([]graph.ExportedList, 0, len(bundle.Lists))
	allowedListIDs := make(map[string]bool)

	for _, l := range bundle.Lists {
		if len(opts.ListIDs) > 0 && !opts.ListIDs[l.ID] {
			continue
		}
		allowedListIDs[l.ID] = true

		tasks := make([]graph.TodoTask, 0, len(l.Tasks))
		for _, t := range l.Tasks {
			if !opts.IncludeCompleted && t.Status == "completed" {
				continue
			}
			tasks = append(tasks, t)
		}
		copied := l
		copied.Tasks = tasks
		filteredLists = append(filteredLists, copied)
	}

	var filteredWarnings []graph.SyncWarning
	for _, w := range bundle.Warnings {
		if len(opts.ListIDs) == 0 || allowedListIDs[w.ListID] {
			filteredWarnings = append(filteredWarnings, w)
		}
	}

	out := ExportBundle{
		SchemaVersion: bundle.SchemaVersion,
		Source:        bundle.Source,
		Timezone:      bundle.Timezone,
		ExportedAt:    bundle.ExportedAt,
		Account:       bundle.Account,
		Warnings:      filteredWarnings,
		Lists:         filteredLists,
	}
	out.Summary = computeSummary(out.Lists, out.Warnings)
	return out
}

func computeSummary(lists []graph.ExportedList, warnings []graph.SyncWarning) SummaryStats {
	stats := SummaryStats{
		ListCount:    len(lists),
		WarningCount: len(warnings),
	}
	for _, l := range lists {
		for _, t := range l.Tasks {
			stats.TaskCount++
			if t.Status == "completed" {
				stats.CompletedCount++
			} else {
				stats.ActiveCount++
			}
			stats.ChecklistItemCount += len(t.ChecklistItems)
		}
	}
	return stats
}
