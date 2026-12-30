package ui

import (
	"fmt"
	"reflect"
	"testing"

	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/table"

	"github.com/taigrr/gico/types"
)

func TestCommitRowsForDay(t *testing.T) {
	commits := [][]types.Commit{
		nil,
		{
			{
				TimeStamp: time.Date(2026, time.August, 5, 9, 30, 0, 0, time.Local),
				Repo:      "/home/tai/code/foss/gico",
				Author:    types.Author{Name: "Tai"},
				Message:   "fix the graph",
			},
		},
	}

	got := commitRowsForDay(commits, 1)
	want := table.Row{"09:30AM", "gico", "Tai", "fix the graph"}
	if len(got) != 1 {
		t.Fatalf("commitRowsForDay returned %d rows, want 1", len(got))
	}
	for i := range want {
		if got[0][i] != want[i] {
			t.Fatalf("commitRowsForDay row[%d] = %q, want %q", i, got[0][i], want[i])
		}
	}
}

func TestCommitRowsForDayOutOfRange(t *testing.T) {
	if got := commitRowsForDay(nil, 0); got != nil {
		t.Fatalf("commitRowsForDay(nil, 0) = %v, want nil", got)
	}
	if got := commitRowsForDay(make([][]types.Commit, 1), -1); got != nil {
		t.Fatalf("commitRowsForDay(_, -1) = %v, want nil", got)
	}
	if got := commitRowsForDay(make([][]types.Commit, 1), 1); got != nil {
		t.Fatalf("commitRowsForDay(_, 1) = %v, want nil", got)
	}
}

func TestCommitLogViewOutOfRange(t *testing.T) {
	log := CommitLog{
		Commits: make([][]types.Commit, 1),
		YearDay: 1,
	}

	if got := log.View(); got != "No commits to display" {
		t.Fatalf("CommitLog.View() = %q, want no commits message", got)
	}
}

func TestCommitLogNavigationPreservesRowsAndCursor(t *testing.T) {
	cases := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"line down", tea.KeyPressMsg{Code: 'j', Text: "j"}},
		{"line up", tea.KeyPressMsg{Code: 'k', Text: "k"}},
		{"page up", tea.KeyPressMsg{Code: 'b', Text: "b"}},
		{"page up special", tea.KeyPressMsg{Code: tea.KeyPgUp}},
		{"page down", tea.KeyPressMsg{Code: 'f', Text: "f"}},
		{"page down special", tea.KeyPressMsg{Code: tea.KeyPgDown}},
		{"space", tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}},
		{"half page up", tea.KeyPressMsg{Code: 'u', Text: "u"}},
		{"half page up control", tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}},
		{"half page down", tea.KeyPressMsg{Code: 'd', Text: "d"}},
		{"half page down control", tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}},
		{"top", tea.KeyPressMsg{Code: 'g', Text: "g"}},
		{"home", tea.KeyPressMsg{Code: tea.KeyHome}},
		{"bottom", tea.KeyPressMsg{Code: 'G', Text: "G"}},
		{"end", tea.KeyPressMsg{Code: tea.KeyEnd}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entries := make([]types.Commit, 40)
			for i := range entries {
				entries[i] = types.Commit{Message: fmt.Sprintf("commit %d", i), Repo: "/repos/gico"}
			}
			log := CommitLog{Year: 2026, YearDay: 0, Commits: [][]types.Commit{entries}, Table: newTable()}
			log.Table.SetHeight(10)
			rows := commitRowsForDay(log.Commits, 0)
			log.Table.SetRows(rows)
			log.Table.SetCursor(20)
			expected, _ := log.Table.Update(tc.msg)
			if expected.Cursor() == 20 {
				t.Fatal("fixture key did not move the table cursor")
			}
			updated, _ := log.Update(tc.msg)
			if !reflect.DeepEqual(updated.Table.Rows(), rows) {
				t.Fatal("navigation replaced the displayed rows")
			}
			if updated.Table.Cursor() != expected.Cursor() {
				t.Fatalf("cursor = %d, want %d", updated.Table.Cursor(), expected.Cursor())
			}
			if !reflect.DeepEqual(updated.Commits, log.Commits) {
				t.Fatal("navigation replaced the loaded commits")
			}
		})
	}
}

func TestCommitLogNavigationUsesConfiguredBindings(t *testing.T) {
	log := CommitLog{Year: 2026, YearDay: 0, Table: newTable()}
	log.Table.SetRows([]table.Row{{"a"}, {"b"}, {"c"}})
	log.Table.KeyMap.LineDown = key.NewBinding(key.WithKeys("x"))
	updated, _ := log.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if updated.Table.Cursor() != 1 || len(updated.Table.Rows()) != 3 {
		t.Fatal("custom navigation binding refreshed the data instead of moving the cursor")
	}
}

func TestCommitLogDateNavigationRefreshesRows(t *testing.T) {
	for _, code := range []rune{tea.KeyUp, tea.KeyDown, tea.KeyLeft, tea.KeyRight} {
		t.Run(tea.KeyPressMsg{Code: code}.String(), func(t *testing.T) {
			log := CommitLog{Year: 2026, YearDay: 1, Table: newTable()}
			log.Table.SetRows([]table.Row{{"old day"}, {"another commit"}})
			log.Table.SetCursor(1)
			updated, _ := log.Update(tea.KeyPressMsg{Code: code})
			if len(updated.Table.Rows()) != 0 {
				t.Fatal("date navigation retained stale rows")
			}
			if len(updated.Commits) != 365 {
				t.Fatalf("loaded %d days, want 365", len(updated.Commits))
			}
		})
	}
}
