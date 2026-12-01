package cpc

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHerdrContext(t *testing.T) {
	for _, tc := range []struct {
		name, env, id, wantError string
	}{
		{"outside", "", "", "Not running inside Herdr"},
		{"stale pane variable", "0", "w5:p3", "Not running inside Herdr"},
		{"missing ID", "1", "", "HERDR_PANE_ID"},
		{"blank ID", "1", " \t", "HERDR_PANE_ID"},
		{"managed pane", "1", "w5:p3", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HERDR_ENV", tc.env)
			t.Setenv("HERDR_PANE_ID", tc.id)
			value, err := herdrPaneID()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || value != "" {
					t.Fatalf("value %q, error %v", value, err)
				}
			} else if err != nil || value != tc.id {
				t.Fatalf("value %q, error %v", value, err)
			}
			for _, l := range []language{zh, en} {
				m := search(newMainMenu(context.Background(), "/project", l), "herdr")
				if tc.env != "1" {
					if len(m.visible()) != 0 {
						t.Fatal("Herdr must be hidden outside Herdr")
					}
					continue
				}
				if m.selectedID() != "herdr" {
					t.Fatal("missing Herdr entry")
				}
				if tc.wantError == "" && !strings.Contains(m.View(), tc.id) {
					t.Fatal("missing pane ID preview")
				}
				m = key(m, tea.KeyEnter)
				if tc.wantError != "" {
					if m.done || m.notice == "" {
						t.Fatal("missing pane ID must not copy")
					}
				} else if !m.done || m.result != tc.id {
					t.Fatalf("copied %q, done %v", m.result, m.done)
				}
			}
		})
	}
}

func TestHerdrCommandErrors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("HERDR_ENV", "")
	t.Setenv("HERDR_PANE_ID", "w5:p3")
	if err := Run(context.Background(), []string{"--print", "herdr"}, "test"); err == nil || !strings.Contains(err.Error(), "Not running inside Herdr") {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := Run(context.Background(), []string{"herdr", "extra"}, "test"); err == nil || !strings.Contains(err.Error(), "Unexpected arguments") {
		t.Fatalf("unexpected error: %v", err)
	}
}
