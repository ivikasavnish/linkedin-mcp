package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tempSchedule(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.MkdirAll(filepath.Join(dir, "linkedin-mcp"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestPlanJobsSpacing(t *testing.T) {
	now := time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC)
	jobs, err := planJobs(scheduleInput{
		Posts:     []schedItem{{Text: "a"}, {Text: "b"}, {Text: "c", At: "2026-12-01T09:00:00Z"}},
		Platforms: []string{"linkedin", "x"},
		Start:     "2026-10-18T09:15:00Z",
		Every:     "12h",
		Label:     "cnc",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 6 {
		t.Fatalf("got %d jobs, want 6 (3 posts × 2 platforms)", len(jobs))
	}
	want := []string{"2026-10-18T09:15:00Z", "2026-10-18T21:15:00Z", "2026-12-01T09:00:00Z"}
	for i, w := range want {
		for _, j := range jobs[i*2 : i*2+2] {
			if got := j.At.UTC().Format(time.RFC3339); got != w {
				t.Errorf("post %d %s at %s, want %s", i, j.Platform, got, w)
			}
			if j.Status != jobPending || j.Label != "cnc" {
				t.Errorf("post %d: status %q label %q", i, j.Status, j.Label)
			}
		}
	}
}

func TestPlanJobsRejects(t *testing.T) {
	now := time.Now()
	cases := map[string]scheduleInput{
		"no posts":     {Platforms: []string{"x"}},
		"bad platform": {Posts: []schedItem{{Text: "a"}}, Platforms: []string{"reddit"}},
		"burst":        {Posts: []schedItem{{Text: "a"}}, Platforms: []string{"x"}, Every: "1m"},
		"past":         {Posts: []schedItem{{Text: "a", At: "2020-01-01T00:00:00Z"}}, Platforms: []string{"x"}},
		"empty text":   {Posts: []schedItem{{Text: "  "}}, Platforms: []string{"x"}},
		"too long":     {Posts: []schedItem{{Text: strings.Repeat("a", 3001)}}, Platforms: []string{"linkedin"}},
	}
	for name, in := range cases {
		if _, err := planJobs(in, now); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestRunDue(t *testing.T) {
	tempSchedule(t)
	now := time.Now()
	var posted []string
	orig := publishJob
	defer func() { publishJob = orig }()
	publishJob = func(_ context.Context, j job) (string, error) {
		if j.Text == "boom" {
			return "", errors.New("api down")
		}
		posted = append(posted, j.Platform+":"+j.Text)
		return "https://example/" + j.ID, nil
	}

	if err := saveJobs([]job{
		{ID: "late", Platform: "x", At: now.Add(-48 * time.Hour), Text: "stale", Status: jobPending},
		{ID: "b", Platform: "x", At: now.Add(-time.Minute), Text: "second", Status: jobPending},
		{ID: "a", Platform: "linkedin", At: now.Add(-2 * time.Minute), Text: "first", Status: jobPending},
		{ID: "f", Platform: "x", At: now.Add(-30 * time.Second), Text: "boom", Status: jobPending},
		{ID: "future", Platform: "x", At: now.Add(time.Hour), Text: "later", Status: jobPending},
		{ID: "gone", Platform: "x", At: now.Add(-time.Minute), Text: "nope", Status: jobCancelled},
	}); err != nil {
		t.Fatal(err)
	}
	for runDue(context.Background(), now) {
	}

	if got := strings.Join(posted, ","); got != "linkedin:first,x:second" {
		t.Fatalf("posted %q, want oldest-first linkedin:first,x:second", got)
	}
	jobs, _ := loadJobs()
	status := map[string]string{}
	for _, j := range jobs {
		status[j.ID] = j.Status
	}
	want := map[string]string{"late": jobMissed, "a": jobDone, "b": jobDone, "f": jobFailed, "future": jobPending, "gone": jobCancelled}
	for id, w := range want {
		if status[id] != w {
			t.Errorf("%s: status %q, want %q", id, status[id], w)
		}
	}
}

func TestCancelByLabel(t *testing.T) {
	tempSchedule(t)
	saveJobs([]job{
		{ID: "1", Label: "cnc", Status: jobPending},
		{ID: "2", Label: "cnc", Status: jobDone},
		{ID: "3", Label: "other", Status: jobPending},
	})
	n, err := cancelJobs(cancelInput{Label: "cnc"})
	if err != nil || n != 1 {
		t.Fatalf("cancelled %d, err %v; want 1 (done jobs stay done)", n, err)
	}
}
