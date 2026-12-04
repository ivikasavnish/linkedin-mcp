package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"
)

// xtabExt serves the packed extension and its update manifest so Chrome's
// ExtensionInstallForcelist policy can install it in every profile. No key:
// Chrome's updater can't send one, and the files hold no secrets.
func xtabExt(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.URL.Path)
	if name != "update.xml" && name != "x-poster.crx" {
		http.NotFound(w, r)
		return
	}
	if name == "x-poster.crx" {
		w.Header().Set("Content-Type", "application/x-chrome-extension")
	}
	http.ServeFile(w, r, filepath.Join(filepath.Dir(tokenPath()), "x-poster", name))
}

// xtab jobs are posted by the x-poster browser extension through the user's
// logged-in x.com tab instead of the paid API. The extension polls /xtab/next,
// posts, then reports to /xtab/done.

// xtabClaimTTL is how long a claimed job may stay "posting" before it is failed
// (extension crashed or tab closed). Never retried: the post may be live.
const xtabClaimTTL = 10 * time.Minute

func xtabNext(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	now := time.Now()
	var claimed *job
	err := updateJobs(func(jobs []job) ([]job, error) {
		best := -1
		for i := range jobs {
			j := &jobs[i]
			if j.Platform != "xtab" {
				continue
			}
			if j.Status == jobPosting && now.Sub(j.PostedAt) > xtabClaimTTL {
				j.Status, j.Error = jobFailed, "extension never reported back; not retried to avoid a double post"
			}
			if j.Status != jobPending || j.At.After(now) {
				continue
			}
			if now.Sub(j.At) > maxLate() {
				j.Status, j.Error = jobMissed, "browser extension was not running at the scheduled time"
				continue
			}
			if best < 0 || j.At.Before(jobs[best].At) {
				best = i
			}
		}
		if best >= 0 {
			jobs[best].Status, jobs[best].PostedAt = jobPosting, now
			j := jobs[best]
			claimed = &j
		}
		return jobs, nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if claimed == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"id": claimed.ID, "text": claimed.Text})
}

func xtabDone(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, URL, Error string }
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&in) != nil || in.ID == "" {
		http.Error(w, "POST {id, url, error}", http.StatusBadRequest)
		return
	}
	found := false
	err := updateJobs(func(jobs []job) ([]job, error) {
		for i := range jobs {
			if jobs[i].ID != in.ID || jobs[i].Platform != "xtab" || jobs[i].Status != jobPosting {
				continue
			}
			found = true
			jobs[i].PostedAt = time.Now()
			if in.Error != "" {
				jobs[i].Status, jobs[i].Error = jobFailed, in.Error
			} else {
				jobs[i].Status, jobs[i].Result = jobDone, in.URL
			}
		}
		return jobs, nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "no such claimed job", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
