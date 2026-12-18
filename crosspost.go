package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type crossPostInput struct {
	Text      string   `json:"text" jsonschema:"post body; **bold** and *italic* become Unicode bold/italic"`
	Targets   []string `json:"targets" jsonschema:"any of linkedin, x, xtab, instagram"`
	MediaURLs []string `json:"media_urls,omitempty" jsonschema:"public image/video URLs; required for instagram (2-10 = carousel), ignored elsewhere"`
	Link      string   `json:"link,omitempty" jsonschema:"optional URL: LinkedIn link card, appended to X text; Instagram captions can't link so it is left out there"`
}

// crossPost validates every target first so a bad Instagram input doesn't
// leave LinkedIn already posted, then publishes to each and reports per target.
func crossPost(ctx context.Context, in crossPostInput) string {
	txt := formatText(strings.TrimSpace(in.Text))
	if txt == "" {
		return "text is required"
	}
	if len(in.Targets) == 0 {
		return "targets is required (linkedin, x, xtab, instagram)"
	}
	xtxt := txt
	if in.Link != "" {
		xtxt += "\n\n" + in.Link
	}
	for _, t := range in.Targets {
		var err error
		switch t {
		case "linkedin":
			if n := len([]rune(txt)); n > 3000 {
				err = fmt.Errorf("%d chars, LinkedIn max is 3000", n)
			}
		case "x", "xtab":
			err = xCheck([]string{xtxt})
		case "instagram":
			ig := igPostInput{Caption: txt, MediaURLs: in.MediaURLs}
			err = igCheck(&ig)
		default:
			err = fmt.Errorf("unknown target, use linkedin, x, xtab or instagram")
		}
		if err != nil {
			return fmt.Sprintf("nothing posted: %s: %v", t, err)
		}
	}

	var b strings.Builder
	for _, t := range in.Targets {
		var res string
		var err error
		switch t {
		case "linkedin":
			var c *Client
			if c, err = localClient(ctx); err == nil {
				var urn string
				if urn, err = c.CreatePost(PostInput{Text: txt, LinkURL: in.Link}); err == nil {
					res = "https://www.linkedin.com/feed/update/" + urn + "/"
				}
			}
		case "x":
			var ids []string
			if ids, err = xPost(xPostInput{Texts: []string{xtxt}}); err == nil {
				res = "https://x.com/i/status/" + ids[0]
			}
		case "xtab":
			j := job{ID: newJobID(), Platform: "xtab", At: time.Now(), Text: xtxt, Status: jobPending}
			if err = updateJobs(func(q []job) ([]job, error) { return append(q, j), nil }); err == nil {
				res = "queued " + j.ID + " for the x-poster extension"
			}
		case "instagram":
			res, err = igPublish(igPostInput{Caption: txt, MediaURLs: in.MediaURLs})
		}
		if err != nil {
			fmt.Fprintf(&b, "%s: failed: %v\n", t, err)
		} else {
			fmt.Fprintf(&b, "%s: %s\n", t, res)
		}
	}
	return b.String()
}
