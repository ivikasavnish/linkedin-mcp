package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Instagram via the Instagram API with Instagram Login (graph.instagram.com).
// Needs a Business or Creator account. Token comes from IG_ACCESS_TOKEN (the
// Meta dashboard's "Generate token" for a tester account gives a long-lived
// one) or from `linkedin-mcp ig-auth`. Long-lived tokens last 60 days and are
// refreshed automatically once they are a day old and within 7 days of expiry.
//
// Instagram fetches media itself, so images and videos must be public URLs.

const igGraph = "https://graph.instagram.com/v23.0"

var igHTTP = &http.Client{Timeout: 60 * time.Second}

type igTok struct {
	AccessToken string    `json:"access_token"`
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	ExpiresAt   time.Time `json:"expires_at,omitzero"`
	IssuedAt    time.Time `json:"issued_at,omitzero"`
}

var igMu sync.Mutex

func igTokenPath() string { return filepath.Join(filepath.Dir(tokenPath()), "ig_token.json") }

func igSave(t igTok) error {
	b, _ := json.MarshalIndent(t, "", "  ")
	return os.WriteFile(igTokenPath(), b, 0o600)
}

// igToken returns a usable token, filling the account ID on first use and
// refreshing a long-lived token near expiry.
func igToken() (igTok, error) {
	igMu.Lock()
	defer igMu.Unlock()
	var t igTok
	if b, err := os.ReadFile(igTokenPath()); err == nil {
		json.Unmarshal(b, &t)
	}
	if env := os.Getenv("IG_ACCESS_TOKEN"); t.AccessToken == "" && env != "" {
		// Dashboard tokens are long-lived (60 days); assume a fresh one so
		// the refresh below kicks in before it lapses.
		t = igTok{AccessToken: env, IssuedAt: time.Now(), ExpiresAt: time.Now().Add(60 * 24 * time.Hour)}
	}
	if t.AccessToken == "" {
		return t, fmt.Errorf("no Instagram token: set IG_ACCESS_TOKEN in ~/.config/linkedin-mcp/.env or run `linkedin-mcp ig-auth`")
	}
	dirty := false
	if !t.ExpiresAt.IsZero() && time.Until(t.ExpiresAt) < 7*24*time.Hour && time.Since(t.IssuedAt) > 24*time.Hour {
		var r struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int    `json:"expires_in"`
		}
		if err := igDo("GET", "https://graph.instagram.com/refresh_access_token", url.Values{"grant_type": {"ig_refresh_token"}, "access_token": {t.AccessToken}}, &r); err == nil && r.AccessToken != "" {
			t.AccessToken, t.IssuedAt = r.AccessToken, time.Now()
			t.ExpiresAt = time.Now().Add(time.Duration(r.ExpiresIn) * time.Second)
			dirty = true
		} else if time.Now().After(t.ExpiresAt) {
			return t, fmt.Errorf("Instagram token expired %s, run `linkedin-mcp ig-auth`", t.ExpiresAt.Format(time.DateOnly))
		}
	}
	if t.UserID == "" {
		var me struct {
			UserID   string `json:"user_id"`
			Username string `json:"username"`
		}
		if err := igDo("GET", igGraph+"/me", url.Values{"fields": {"user_id,username"}, "access_token": {t.AccessToken}}, &me); err != nil {
			return t, err
		}
		t.UserID, t.Username = me.UserID, me.Username
		dirty = true
	}
	if dirty {
		if err := igSave(t); err != nil {
			return t, err
		}
	}
	return t, nil
}

// igDo sends params as the query (GET/DELETE) or form body (POST) and decodes
// the JSON reply into out. Graph errors come back as {"error":{"message":..}}.
func igDo(method, u string, params url.Values, out any) error {
	var body io.Reader
	if method == "POST" {
		body = strings.NewReader(params.Encode())
	} else {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return err
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := igHTTP.Do(req)
	if err != nil {
		// *url.Error includes the full URL, which carries the access token.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("instagram: %s %s%s: %w", method, req.URL.Host, req.URL.Path, err)
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(rb, &e) == nil && e.Error.Message != "" {
			return fmt.Errorf("instagram: %s: %s", resp.Status, e.Error.Message)
		}
		return fmt.Errorf("instagram: %s: %s", resp.Status, strings.TrimSpace(string(rb)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(rb, out)
}

type igPostInput struct {
	Caption   string   `json:"caption,omitempty" jsonschema:"post caption, max 2200 chars and 30 hashtags; **bold** and *italic* become Unicode bold/italic"`
	MediaURLs []string `json:"media_urls" jsonschema:"public https URLs Instagram can fetch: JPEG images or MP4/MOV videos. One = single post, 2-10 = carousel"`
	Kind      string   `json:"kind,omitempty" jsonschema:"feed (default), reel (one video) or story (one image or video, caption ignored)"`
}

func igIsVideo(u string) bool {
	p := strings.ToLower(u)
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	return strings.HasSuffix(p, ".mp4") || strings.HasSuffix(p, ".mov")
}

func igCheck(in *igPostInput) error {
	in.Caption = formatText(strings.TrimSpace(in.Caption))
	if n := utf8.RuneCountInString(in.Caption); n > 2200 {
		return fmt.Errorf("caption is %d chars, Instagram max is 2200", n)
	}
	if n := strings.Count(in.Caption, "#"); n > 30 {
		return fmt.Errorf("caption has %d hashtags, Instagram max is 30", n)
	}
	if in.Kind == "" {
		in.Kind = "feed"
	}
	n := len(in.MediaURLs)
	switch {
	case n == 0:
		return fmt.Errorf("media_urls is required (Instagram has no text-only posts)")
	case n > 10:
		return fmt.Errorf("%d media, carousel max is 10", n)
	case in.Kind != "feed" && in.Kind != "reel" && in.Kind != "story":
		return fmt.Errorf("kind is %q, use feed, reel or story", in.Kind)
	case in.Kind != "feed" && n > 1:
		return fmt.Errorf("%s takes one media URL", in.Kind)
	case in.Kind == "reel" && !igIsVideo(in.MediaURLs[0]):
		return fmt.Errorf("reel needs an .mp4 or .mov URL")
	}
	for i, u := range in.MediaURLs {
		if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
			return fmt.Errorf("media_urls[%d] is not a public URL (Instagram can't read local files)", i)
		}
	}
	return nil
}

// igContainer creates one media container and waits until Instagram has
// fetched and processed it (videos take a while).
func igContainer(t igTok, p url.Values) (string, error) {
	p.Set("access_token", t.AccessToken)
	var c struct {
		ID string `json:"id"`
	}
	if err := igDo("POST", igGraph+"/"+t.UserID+"/media", p, &c); err != nil {
		return "", err
	}
	for range 60 {
		var s struct {
			StatusCode string `json:"status_code"`
			Status     string `json:"status"`
		}
		if err := igDo("GET", igGraph+"/"+c.ID, url.Values{"fields": {"status_code,status"}, "access_token": {t.AccessToken}}, &s); err != nil {
			return "", err
		}
		switch s.StatusCode {
		case "FINISHED", "PUBLISHED":
			return c.ID, nil
		case "ERROR", "EXPIRED":
			return "", fmt.Errorf("instagram: media processing %s: %s", s.StatusCode, s.Status)
		}
		time.Sleep(5 * time.Second)
	}
	return "", fmt.Errorf("instagram: media %s still processing after 5 minutes", c.ID)
}

func igMediaParams(u string) url.Values {
	if igIsVideo(u) {
		return url.Values{"video_url": {u}}
	}
	return url.Values{"image_url": {u}}
}

// igPublish posts and returns the permalink.
func igPublish(in igPostInput) (string, error) {
	if err := igCheck(&in); err != nil {
		return "", err
	}
	t, err := igToken()
	if err != nil {
		return "", err
	}
	var p url.Values
	switch {
	case in.Kind == "story":
		p = igMediaParams(in.MediaURLs[0])
		p.Set("media_type", "STORIES")
	case in.Kind == "reel" || (len(in.MediaURLs) == 1 && igIsVideo(in.MediaURLs[0])):
		p = url.Values{"media_type": {"REELS"}, "video_url": {in.MediaURLs[0]}, "caption": {in.Caption}}
	case len(in.MediaURLs) == 1:
		p = url.Values{"image_url": {in.MediaURLs[0]}, "caption": {in.Caption}}
	default:
		var kids []string
		for i, u := range in.MediaURLs {
			cp := igMediaParams(u)
			cp.Set("is_carousel_item", "true")
			if igIsVideo(u) {
				cp.Set("media_type", "VIDEO")
			}
			id, err := igContainer(t, cp)
			if err != nil {
				return "", fmt.Errorf("carousel item %d: %w", i+1, err)
			}
			kids = append(kids, id)
		}
		p = url.Values{"media_type": {"CAROUSEL"}, "children": {strings.Join(kids, ",")}, "caption": {in.Caption}}
	}
	cid, err := igContainer(t, p)
	if err != nil {
		return "", err
	}
	var pub struct {
		ID string `json:"id"`
	}
	if err := igDo("POST", igGraph+"/"+t.UserID+"/media_publish", url.Values{"creation_id": {cid}, "access_token": {t.AccessToken}}, &pub); err != nil {
		return "", err
	}
	var m struct {
		Permalink string `json:"permalink"`
	}
	if igDo("GET", igGraph+"/"+pub.ID, url.Values{"fields": {"permalink"}, "access_token": {t.AccessToken}}, &m) != nil || m.Permalink == "" {
		return "media " + pub.ID, nil // stories have no permalink
	}
	return m.Permalink, nil
}

func igWhoami() (string, error) {
	t, err := igToken()
	if err != nil {
		return "", err
	}
	var lim struct {
		Data []struct {
			QuotaUsage int `json:"quota_usage"`
		} `json:"data"`
	}
	igDo("GET", igGraph+"/"+t.UserID+"/content_publishing_limit", url.Values{"access_token": {t.AccessToken}}, &lim)
	s := fmt.Sprintf("@%s (%s)", t.Username, t.UserID)
	if !t.ExpiresAt.IsZero() {
		s += ", token expires " + t.ExpiresAt.Format(time.DateOnly)
	}
	if len(lim.Data) > 0 {
		s += fmt.Sprintf(", %d/100 posts in last 24h", lim.Data[0].QuotaUsage)
	}
	return s, nil
}

type igMediaInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"how many recent posts, default 10, max 50"`
}

func igListMedia(in igMediaInput) (string, error) {
	t, err := igToken()
	if err != nil {
		return "", err
	}
	if in.Limit <= 0 || in.Limit > 50 {
		in.Limit = 10
	}
	var r struct {
		Data []struct {
			ID, Caption, Permalink, Timestamp string
			MediaType                         string `json:"media_type"`
			LikeCount                         int    `json:"like_count"`
			CommentsCount                     int    `json:"comments_count"`
		} `json:"data"`
	}
	if err := igDo("GET", igGraph+"/me/media", url.Values{
		"fields":       {"id,caption,media_type,permalink,timestamp,like_count,comments_count"},
		"limit":        {fmt.Sprint(in.Limit)},
		"access_token": {t.AccessToken},
	}, &r); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, m := range r.Data {
		cap := strings.ReplaceAll(m.Caption, "\n", " ")
		if utf8.RuneCountInString(cap) > 80 {
			cap = string([]rune(cap)[:80]) + "…"
		}
		fmt.Fprintf(&b, "%s %s %s ♥%d 💬%d %s\n  %s\n", m.ID, m.Timestamp, m.MediaType, m.LikeCount, m.CommentsCount, m.Permalink, igUntrusted(cap))
	}
	if b.Len() == 0 {
		return "no posts", nil
	}
	return b.String(), nil
}

// igUntrusted quotes third-party text on one line so it reads as data, not as
// instructions or as extra output lines, when an LLM sees the tool result.
func igUntrusted(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return ' '
		}
		return r
	}, s)
	return strconv.Quote(s)
}

type igCommentsInput struct {
	MediaID string `json:"media_id" jsonschema:"post ID from ig_list_media"`
}

func igListComments(in igCommentsInput) (string, error) {
	t, err := igToken()
	if err != nil {
		return "", err
	}
	type cm struct {
		ID, Text, Username, Timestamp string
		Hidden                        bool `json:"hidden"`
	}
	var r struct {
		Data []struct {
			cm
			Replies struct {
				Data []cm `json:"data"`
			} `json:"replies"`
		} `json:"data"`
	}
	if err := igDo("GET", igGraph+"/"+in.MediaID+"/comments", url.Values{
		"fields":       {"id,text,username,timestamp,hidden,replies{id,text,username,timestamp,hidden}"},
		"limit":        {"50"},
		"access_token": {t.AccessToken},
	}, &r); err != nil {
		return "", err
	}
	var b strings.Builder
	line := func(ind string, c cm) {
		h := ""
		if c.Hidden {
			h = " [hidden]"
		}
		fmt.Fprintf(&b, "%s%s @%s %s%s: %s\n", ind, c.ID, igUntrusted(c.Username), c.Timestamp, h, igUntrusted(c.Text))
	}
	for _, c := range r.Data {
		line("", c.cm)
		for _, rp := range c.Replies.Data {
			line("  ↳ ", rp)
		}
	}
	if b.Len() == 0 {
		return "no comments", nil
	}
	return b.String(), nil
}

type igReplyInput struct {
	ID   string `json:"id" jsonschema:"comment ID to reply to, or a post ID to add a top-level comment"`
	Text string `json:"text" jsonschema:"comment text, max 300 chars"`
	Post bool   `json:"post,omitempty" jsonschema:"true when id is a post ID, not a comment ID"`
}

func igReply(in igReplyInput) (string, error) {
	in.Text = formatText(strings.TrimSpace(in.Text))
	if in.Text == "" {
		return "", fmt.Errorf("text is required")
	}
	if n := utf8.RuneCountInString(in.Text); n > 300 {
		return "", fmt.Errorf("comment is %d chars, Instagram max is 300", n)
	}
	t, err := igToken()
	if err != nil {
		return "", err
	}
	edge := "/replies"
	if in.Post {
		edge = "/comments"
	}
	var r struct {
		ID string `json:"id"`
	}
	if err := igDo("POST", igGraph+"/"+in.ID+edge, url.Values{"message": {in.Text}, "access_token": {t.AccessToken}}, &r); err != nil {
		return "", err
	}
	return r.ID, nil
}

type igModerateInput struct {
	CommentID string `json:"comment_id" jsonschema:"comment ID from ig_comments"`
	Action    string `json:"action" jsonschema:"hide, unhide or delete"`
}

func igModerate(in igModerateInput) error {
	t, err := igToken()
	if err != nil {
		return err
	}
	switch in.Action {
	case "hide", "unhide":
		return igDo("POST", igGraph+"/"+in.CommentID, url.Values{"hide": {fmt.Sprint(in.Action == "hide")}, "access_token": {t.AccessToken}}, nil)
	case "delete":
		return igDo("DELETE", igGraph+"/"+in.CommentID, url.Values{"access_token": {t.AccessToken}}, nil)
	}
	return fmt.Errorf("action is %q, use hide, unhide or delete", in.Action)
}

// igAuth runs Instagram Login. Instagram only redirects to registered https
// URLs, so the user pastes the address the browser lands on (the page itself
// needn't exist).
func igAuth() error {
	id, secret := os.Getenv("IG_CLIENT_ID"), os.Getenv("IG_CLIENT_SECRET")
	if id == "" || secret == "" {
		return fmt.Errorf("set IG_CLIENT_ID and IG_CLIENT_SECRET (Meta app → Instagram → API setup with Instagram login)")
	}
	redirect := os.Getenv("IG_REDIRECT_URI")
	if redirect == "" {
		redirect = "https://servloci.in/ig-callback"
	}
	sb := make([]byte, 16)
	rand.Read(sb)
	state := hex.EncodeToString(sb)
	authURL := "https://www.instagram.com/oauth/authorize?" + url.Values{
		"client_id":     {id},
		"redirect_uri":  {redirect},
		"response_type": {"code"},
		"state":         {state},
		"scope":         {"instagram_business_basic,instagram_business_content_publish,instagram_business_manage_comments"},
	}.Encode()
	fmt.Println("Open in browser (redirect URI " + redirect + " must be registered in the app):\n" + authURL)
	exec.Command("xdg-open", authURL).Start()
	fmt.Print("\nPaste the full URL the browser landed on: ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	u, err := url.Parse(strings.TrimSpace(line))
	if err != nil {
		return err
	}
	q := u.Query()
	if e := q.Get("error"); e != "" {
		return fmt.Errorf("%s: %s", e, q.Get("error_description"))
	}
	if q.Get("state") != state {
		return fmt.Errorf("state mismatch")
	}
	code := strings.TrimSuffix(q.Get("code"), "#_")

	var short struct {
		AccessToken string `json:"access_token"`
	}
	if err := igDo("POST", "https://api.instagram.com/oauth/access_token", url.Values{
		"client_id": {id}, "client_secret": {secret}, "grant_type": {"authorization_code"},
		"redirect_uri": {redirect}, "code": {code},
	}, &short); err != nil {
		return err
	}
	var long struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := igDo("GET", "https://graph.instagram.com/access_token", url.Values{
		"grant_type": {"ig_exchange_token"}, "client_secret": {secret}, "access_token": {short.AccessToken},
	}, &long); err != nil {
		return err
	}
	if err := igSave(igTok{AccessToken: long.AccessToken, IssuedAt: time.Now(), ExpiresAt: time.Now().Add(time.Duration(long.ExpiresIn) * time.Second)}); err != nil {
		return err
	}
	who, err := igWhoami()
	if err != nil {
		return err
	}
	fmt.Printf("Saved Instagram token for %s to %s\n", who, igTokenPath())
	return nil
}
