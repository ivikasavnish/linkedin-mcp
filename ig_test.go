package main

import (
	"testing"
	"time"
)

func TestIgCheck(t *testing.T) {
	img, vid := "https://e.com/a.jpg", "https://e.com/v.mp4?x=1"
	ok := []igPostInput{
		{MediaURLs: []string{img}},
		{MediaURLs: []string{img, vid}},
		{MediaURLs: []string{vid}, Kind: "reel"},
		{MediaURLs: []string{img}, Kind: "story"},
	}
	for i, in := range ok {
		if err := igCheck(&in); err != nil {
			t.Errorf("ok[%d]: %v", i, err)
		}
	}
	bad := []igPostInput{
		{Caption: "text only"},
		{MediaURLs: []string{img}, Kind: "reel"},
		{MediaURLs: []string{img, img}, Kind: "story"},
		{MediaURLs: []string{"/home/me/a.jpg"}},
		{MediaURLs: make([]string, 11)},
	}
	for i, in := range bad {
		if err := igCheck(&in); err == nil {
			t.Errorf("bad[%d] passed", i)
		}
	}
}

func TestPlanJobsInstagram(t *testing.T) {
	now := time.Now()
	in := scheduleInput{Platforms: []string{"instagram"}, Posts: []schedItem{{Text: "hi"}}}
	if _, err := planJobs(in, now); err == nil {
		t.Fatal("instagram post without media accepted")
	}
	in.Posts[0].MediaURLs = []string{"https://e.com/a.jpg"}
	jobs, err := planJobs(in, now)
	if err != nil || len(jobs) != 1 || len(jobs[0].MediaURLs) != 1 {
		t.Fatalf("jobs=%v err=%v", jobs, err)
	}
}
