package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Scheduled posting. Jobs live in schedule.json next to token.json so they
// survive restarts; the http daemon runs the worker that publishes them. One
// job per (post, platform), so a LinkedIn failure never blocks the X post.

const (
	jobPending   = "pending"
	jobPosting   = "posting"
	jobDone      = "done"
	jobFailed    = "failed"
	jobMissed    = "missed"
	jobCancelled = "cancelled"
)

type job struct {
	ID         string    `json:"id"`
	Label      string    `json:"label,omitempty"`
	Platform   string    `json:"platform"` // linkedin, x, xtab or instagram
	At         time.Time `json:"at"`
	Text       string    `json:"text"`
	Visibility string    `json:"visibility,omitempty"`
	MediaURLs  []string  `json:"media_urls,omitempty"`
	Status     string    `json:"status"`
	Result     string    `json:"result,omitempty"` // post URL once published
	Error      string    `json:"error,omitempty"`
	PostedAt   time.Time `json:"posted_at,omitzero"`
}

var schedMu sync.Mutex

func schedulePath() string { return filepath.Join(filepath.Dir(tokenPath()), "schedule.json") }

func loadJobs() ([]job, error) {
	b, err := os.ReadFile(schedulePath())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var jobs []job
	if err := json.Unmarshal(b, &jobs); err != nil {
		return nil, fmt.Errorf("%s: %w", schedulePath(), err)
	}
	return jobs, nil
}

// saveJobs writes atomically so a crash mid-write can't lose the queue.
func saveJobs(jobs []job) error {
	b, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	tmp := schedulePath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, schedulePath())
}

// updateJobs runs fn on the queue under the lock and saves the result.
func updateJobs(fn func([]job) ([]job, error)) error {
	schedMu.Lock()
	defer schedMu.Unlock()
	jobs, err := loadJobs()
	if err != nil {
		return err
	}
	if jobs, err = fn(jobs); err != nil {
		return err
	}
	return saveJobs(jobs)
}

type schedItem struct {
	Text      string   `json:"text" jsonschema:"post body; **bold** and *italic* become Unicode bold/italic"`
	At        string   `json:"at,omitempty" jsonschema:"when to post: RFC3339 or 'YYYY-MM-DD HH:MM' in server local time; omit to space evenly from start"`
	MediaURLs []string `json:"media_urls,omitempty" jsonschema:"Instagram only (required there): public image/video URLs, 2-10 = carousel"`
}

type scheduleInput struct {
	Posts      []schedItem `json:"posts" jsonschema:"posts to schedule, in order"`
	Platforms  []string    `json:"platforms" jsonschema:"any of linkedin, x (API, paid), xtab (browser extension, free), instagram"`
	Start      string      `json:"start,omitempty" jsonschema:"first slot for posts without 'at' (default: now + 'every')"`
	Every      string      `json:"every,omitempty" jsonschema:"gap between posts without 'at', Go duration like 24h or 12h (default 24h, min 10m)"`
	Jitter     string      `json:"jitter,omitempty" jsonschema:"random delay added to each slot, e.g. 30m, so posts don't land at the same minute"`
	Visibility string      `json:"visibility,omitempty" jsonschema:"LinkedIn only: PUBLIC (default) or CONNECTIONS"`
	Label      string      `json:"label,omitempty" jsonschema:"campaign name, used to list or cancel the batch"`
}

func parseWhen(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("bad time %q, use RFC3339 or 'YYYY-MM-DD HH:MM'", s)
}

func newJobID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// planJobs validates everything before anything is queued, so a batch is
// accepted whole or not at all.
func planJobs(in scheduleInput, now time.Time) ([]job, error) {
	if len(in.Posts) == 0 {
		return nil, fmt.Errorf("posts is required")
	}
	if len(in.Posts) > 500 {
		return nil, fmt.Errorf("%d posts, max 500 per call", len(in.Posts))
	}
	if len(in.Platforms) == 0 {
		return nil, fmt.Errorf("platforms is required (linkedin, x, xtab, instagram)")
	}
	seen := map[string]bool{}
	for _, p := range in.Platforms {
		if p != "linkedin" && p != "x" && p != "xtab" && p != "instagram" {
			return nil, fmt.Errorf("unknown platform %q, use linkedin, x, xtab or instagram", p)
		}
		seen[p] = true
	}
	every := 24 * time.Hour
	if in.Every != "" {
		d, err := time.ParseDuration(in.Every)
		if err != nil {
			return nil, fmt.Errorf("every: %w", err)
		}
		if d < 10*time.Minute {
			return nil, fmt.Errorf("every is %s, min 10m (bursts get accounts flagged as spam)", d)
		}
		every = d
	}
	var jitter time.Duration
	if in.Jitter != "" {
		d, err := time.ParseDuration(in.Jitter)
		if err != nil || d < 0 {
			return nil, fmt.Errorf("bad jitter %q", in.Jitter)
		}
		jitter = d
	}
	start := now.Add(every)
	if in.Start != "" {
		t, err := parseWhen(in.Start)
		if err != nil {
			return nil, fmt.Errorf("start: %w", err)
		}
		start = t
	}

	var jobs []job
	slot := 0
	for i, p := range in.Posts {
		txt := formatText(strings.TrimSpace(p.Text))
		if txt == "" {
			return nil, fmt.Errorf("posts[%d] is empty", i)
		}
		if n := utf8.RuneCountInString(txt); seen["linkedin"] && n > 3000 {
			return nil, fmt.Errorf("posts[%d] is %d chars, LinkedIn max is 3000", i, n)
		}
		if seen["x"] || seen["xtab"] {
			if err := xCheck([]string{txt}); err != nil {
				return nil, fmt.Errorf("posts[%d]: %w", i, err)
			}
		}
		if seen["instagram"] {
			ig := igPostInput{Caption: txt, MediaURLs: p.MediaURLs}
			if err := igCheck(&ig); err != nil {
				return nil, fmt.Errorf("posts[%d]: %w", i, err)
			}
		}
		var at time.Time
		if p.At != "" {
			t, err := parseWhen(p.At)
			if err != nil {
				return nil, fmt.Errorf("posts[%d]: %w", i, err)
			}
			at = t
		} else {
			at = start.Add(time.Duration(slot) * every)
			slot++
		}
		if jitter > 0 {
			n, _ := rand.Int(rand.Reader, big.NewInt(int64(jitter)))
			at = at.Add(time.Duration(n.Int64()))
		}
		if !at.After(now) {
			return nil, fmt.Errorf("posts[%d] is scheduled in the past (%s)", i, at.Format(time.RFC3339))
		}
		for _, plat := range in.Platforms {
			j := job{ID: newJobID(), Label: in.Label, Platform: plat, At: at, Text: txt, Status: jobPending}
			if plat == "linkedin" {
				j.Visibility = in.Visibility
			}
			if plat == "instagram" {
				j.MediaURLs = p.MediaURLs
			}
			jobs = append(jobs, j)
		}
	}
	return jobs, nil
}

type listInput struct {
	Status string `json:"status,omitempty" jsonschema:"pending, done, failed, missed, cancelled (default: all)"`
	Label  string `json:"label,omitempty" jsonschema:"only this campaign"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max jobs to show (default 50)"`
}

type cancelInput struct {
	IDs   []string `json:"ids,omitempty" jsonschema:"job IDs from list_scheduled"`
	Label string   `json:"label,omitempty" jsonschema:"cancel every pending job in this campaign"`
}

func clip(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

func listJobs(in listInput) (string, error) {
	schedMu.Lock()
	jobs, err := loadJobs()
	schedMu.Unlock()
	if err != nil {
		return "", err
	}
	sort.SliceStable(jobs, func(a, b int) bool { return jobs[a].At.Before(jobs[b].At) })
	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	counts := map[string]int{}
	var b strings.Builder
	shown := 0
	for _, j := range jobs {
		if in.Label != "" && j.Label != in.Label {
			continue
		}
		counts[j.Status]++
		if in.Status != "" && j.Status != in.Status {
			continue
		}
		if shown < limit {
			fmt.Fprintf(&b, "%s  %s  %-8s %-9s %s", j.ID, j.At.Local().Format("2006-01-02 15:04"), j.Platform, j.Status, clip(j.Text, 60))
			if j.Result != "" {
				b.WriteString("  " + j.Result)
			}
			if j.Error != "" {
				b.WriteString("  error: " + j.Error)
			}
			b.WriteString("\n")
		}
		shown++
	}
	if shown > limit {
		fmt.Fprintf(&b, "… %d more\n", shown-limit)
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sum []string
	for _, k := range keys {
		sum = append(sum, fmt.Sprintf("%s=%d", k, counts[k]))
	}
	if len(sum) == 0 {
		return "no scheduled posts", nil
	}
	return strings.Join(sum, " ") + "\n" + b.String(), nil
}

func cancelJobs(in cancelInput) (int, error) {
	if len(in.IDs) == 0 && in.Label == "" {
		return 0, fmt.Errorf("give ids or label")
	}
	ids := map[string]bool{}
	for _, id := range in.IDs {
		ids[id] = true
	}
	n := 0
	err := updateJobs(func(jobs []job) ([]job, error) {
		for i := range jobs {
			if jobs[i].Status == jobPending && (ids[jobs[i].ID] || (in.Label != "" && jobs[i].Label == in.Label)) {
				jobs[i].Status = jobCancelled
				n++
			}
		}
		return jobs, nil
	})
	return n, err
}

// maxLate is how overdue a job may be and still post. Anything older (server
// was down) is marked missed instead of burst-posted on startup.
func maxLate() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("SCHEDULE_MAX_LATE")); err == nil && d > 0 {
		return d
	}
	return 2 * time.Hour
}

// runScheduler publishes due jobs until ctx ends. Jobs left in "posting" by a
// crash are marked failed, never retried: the post may already be live.
func runScheduler(ctx context.Context) {
	if err := updateJobs(func(jobs []job) ([]job, error) {
		for i := range jobs {
			if jobs[i].Status == jobPosting {
				jobs[i].Status, jobs[i].Error = jobFailed, "interrupted while posting; not retried to avoid a double post"
			}
		}
		return jobs, nil
	}); err != nil {
		log.Printf("scheduler: %v", err)
	}
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		for runDue(ctx, time.Now()) {
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// runDue claims and publishes the oldest due job. It reports whether it did
// anything, so the caller can drain a backlog without waiting a tick.
func runDue(ctx context.Context, now time.Time) bool {
	var claimed *job
	err := updateJobs(func(jobs []job) ([]job, error) {
		best := -1
		for i := range jobs {
			if jobs[i].Status != jobPending || jobs[i].At.After(now) || jobs[i].Platform == "xtab" {
				continue // xtab jobs are claimed by the browser extension
			}
			if now.Sub(jobs[i].At) > maxLate() {
				jobs[i].Status, jobs[i].Error = jobMissed, "server was not running at the scheduled time"
				continue
			}
			if best < 0 || jobs[i].At.Before(jobs[best].At) {
				best = i
			}
		}
		if best >= 0 {
			jobs[best].Status = jobPosting
			j := jobs[best]
			claimed = &j
		}
		return jobs, nil
	})
	if err != nil {
		log.Printf("scheduler: %v", err)
		return false
	}
	if claimed == nil {
		return false
	}

	result, perr := publishJob(ctx, *claimed)
	if err := updateJobs(func(jobs []job) ([]job, error) {
		for i := range jobs {
			if jobs[i].ID != claimed.ID {
				continue
			}
			jobs[i].PostedAt = time.Now()
			if perr != nil {
				jobs[i].Status, jobs[i].Error = jobFailed, perr.Error()
			} else {
				jobs[i].Status, jobs[i].Result = jobDone, result
			}
		}
		return jobs, nil
	}); err != nil {
		log.Printf("scheduler: %v", err)
	}
	if perr != nil {
		log.Printf("scheduler: %s %s failed: %v", claimed.Platform, claimed.ID, perr)
	} else {
		log.Printf("scheduler: %s %s posted %s", claimed.Platform, claimed.ID, result)
	}
	return true
}

// publishJob is a var so tests can stub out the network.
var publishJob = func(ctx context.Context, j job) (string, error) {
	switch j.Platform {
	case "linkedin":
		c, err := localClient(ctx)
		if err != nil {
			return "", err
		}
		urn, err := c.CreatePost(PostInput{Text: j.Text, Visibility: j.Visibility})
		if err != nil {
			return "", err
		}
		return "https://www.linkedin.com/feed/update/" + urn + "/", nil
	case "x":
		ids, err := xPost(xPostInput{Texts: []string{j.Text}})
		if err != nil {
			return "", err
		}
		return "https://x.com/i/status/" + ids[0], nil
	case "instagram":
		return igPublish(igPostInput{Caption: j.Text, MediaURLs: j.MediaURLs})
	}
	return "", fmt.Errorf("unknown platform %q", j.Platform)
}
