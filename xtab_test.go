package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestXtabFlow(t *testing.T) {
	tempSchedule(t)
	now := time.Now()
	if err := saveJobs([]job{
		{ID: "x1", Platform: "x", At: now.Add(-time.Minute), Status: jobPending, Text: "api"},
		{ID: "t1", Platform: "xtab", At: now.Add(-time.Minute), Status: jobPending, Text: "hi"},
		{ID: "t2", Platform: "xtab", At: now.Add(time.Hour), Status: jobPending, Text: "later"},
	}); err != nil {
		t.Fatal(err)
	}
	next := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		xtabNext(w, httptest.NewRequest("POST", "/xtab/next", nil))
		return w
	}
	if w := next(); w.Code != 200 || !strings.Contains(w.Body.String(), `"id":"t1"`) {
		t.Fatalf("next: %d %s", w.Code, w.Body)
	}
	if w := next(); w.Code != http.StatusNoContent {
		t.Fatalf("second next should be empty, got %d %s", w.Code, w.Body)
	}
	w := httptest.NewRecorder()
	xtabDone(w, httptest.NewRequest("POST", "/xtab/done", strings.NewReader(`{"id":"t1","url":"https://x.com/i/status/9"}`)))
	if w.Code != http.StatusNoContent {
		t.Fatalf("done: %d %s", w.Code, w.Body)
	}
	jobs, _ := loadJobs()
	for _, j := range jobs {
		want := map[string]string{"x1": jobPending, "t1": jobDone, "t2": jobPending}[j.ID]
		if j.Status != want {
			t.Errorf("%s: status %s, want %s", j.ID, j.Status, want)
		}
	}
}
