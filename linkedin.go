package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const apiBase = "https://api.linkedin.com"

type Token struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
	PersonURN   string    `json:"person_urn"`
	Name        string    `json:"name"`
}

func tokenPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "linkedin-mcp", "token.json")
}

func loadToken() (*Token, error) {
	if t := os.Getenv("LINKEDIN_ACCESS_TOKEN"); t != "" {
		c := &Client{tok: &Token{AccessToken: t}}
		if err := c.fillProfile(); err != nil {
			return nil, err
		}
		return c.tok, nil
	}
	b, err := os.ReadFile(tokenPath())
	if err != nil {
		return nil, fmt.Errorf("no token, run `linkedin-mcp auth` first: %w", err)
	}
	var t Token
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, err
	}
	if !t.ExpiresAt.IsZero() && time.Now().After(t.ExpiresAt) {
		return nil, fmt.Errorf("token expired %s, run `linkedin-mcp auth` again", t.ExpiresAt.Format(time.DateOnly))
	}
	return &t, nil
}

func saveToken(t *Token) error {
	p := tokenPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(t, "", "  ")
	return os.WriteFile(p, b, 0o600)
}

type Client struct {
	tok *Token
}

func apiVersion() string {
	if v := os.Getenv("LINKEDIN_API_VERSION"); v != "" {
		return v
	}
	return "202607"
}

// do sends a request and decodes JSON response into out (if non-nil). Returns response headers.
func (c *Client) do(method, path string, body, out any) (http.Header, error) {
	return c.doWith(method, path, body, out, nil)
}

// doWith is do with extra request headers (e.g. X-RestLi-Method).
func (c *Client) doWith(method, path string, body, out any, hdr map[string]string) (http.Header, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, apiBase+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.tok.AccessToken)
	req.Header.Set("LinkedIn-Version", apiVersion())
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, data)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return nil, err
		}
	}
	return resp.Header, nil
}

func (c *Client) fillProfile() error {
	var u struct {
		Sub  string `json:"sub"`
		Name string `json:"name"`
	}
	if _, err := c.do("GET", "/v2/userinfo", nil, &u); err != nil {
		return err
	}
	c.tok.PersonURN = "urn:li:person:" + u.Sub
	c.tok.Name = u.Name
	return nil
}

// images resolves image_paths and images_base64 to raw bytes.
func (in PostInput) images() ([][]byte, error) {
	var out [][]byte
	for _, p := range in.ImagePaths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	for i, s := range in.ImagesBase64 {
		if _, after, ok := strings.Cut(s, ";base64,"); ok { // allow data: URLs
			s = after
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, fmt.Errorf("images_base64[%d]: %w", i, err)
		}
		out = append(out, b)
	}
	return out, nil
}

func (c *Client) uploadImage(owner string, data []byte) (string, error) {
	if len(data) > 8<<20 {
		return "", fmt.Errorf("image is %d bytes, max 8MB", len(data))
	}
	// check content, not extension, so a non-image file can't be posted publicly
	switch ct := http.DetectContentType(data); ct {
	case "image/jpeg", "image/png", "image/gif":
	default:
		return "", fmt.Errorf("image is %s, only jpg/png/gif allowed", ct)
	}
	var init struct {
		Value struct {
			UploadURL string `json:"uploadUrl"`
			Image     string `json:"image"`
		} `json:"value"`
	}
	req := map[string]any{"initializeUploadRequest": map[string]any{"owner": owner}}
	if _, err := c.do("POST", "/rest/images?action=initializeUpload", req, &init); err != nil {
		return "", err
	}
	put, err := http.NewRequest("PUT", init.Value.UploadURL, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	put.Header.Set("Authorization", "Bearer "+c.tok.AccessToken)
	resp, err := http.DefaultClient.Do(put)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("image upload: %s: %s", resp.Status, b)
	}
	return init.Value.Image, nil
}

// uploadVideo sends a local mp4 through LinkedIn's Videos API (init, multipart PUT,
// finalize) and waits until LinkedIn has processed it, returning the video URN.
func (c *Client) uploadVideo(owner, path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) < 75<<10 || len(data) > 500<<20 {
		return "", fmt.Errorf("video is %d bytes, LinkedIn needs 75KB-500MB", len(data))
	}
	// check content, not extension, so a non-video file can't be posted publicly
	if ct := http.DetectContentType(data); ct != "video/mp4" {
		return "", fmt.Errorf("video is %s, only mp4 allowed", ct)
	}
	var init struct {
		Value struct {
			Video        string `json:"video"`
			UploadToken  string `json:"uploadToken"`
			Instructions []struct {
				UploadURL string `json:"uploadUrl"`
				FirstByte int    `json:"firstByte"`
				LastByte  int    `json:"lastByte"`
			} `json:"uploadInstructions"`
		} `json:"value"`
	}
	req := map[string]any{"initializeUploadRequest": map[string]any{
		"owner": owner, "fileSizeBytes": len(data), "uploadCaptions": false, "uploadThumbnail": false,
	}}
	if _, err := c.do("POST", "/rest/videos?action=initializeUpload", req, &init); err != nil {
		return "", err
	}

	var etags []string
	for i, part := range init.Value.Instructions {
		put, err := http.NewRequest("PUT", part.UploadURL, bytes.NewReader(data[part.FirstByte:part.LastByte+1]))
		if err != nil {
			return "", err
		}
		put.Header.Set("Content-Type", "application/octet-stream")
		resp, err := http.DefaultClient.Do(put)
		if err != nil {
			return "", err
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("video part %d upload: %s: %s", i+1, resp.Status, b)
		}
		etags = append(etags, resp.Header.Get("ETag"))
	}

	fin := map[string]any{"finalizeUploadRequest": map[string]any{
		"video": init.Value.Video, "uploadToken": init.Value.UploadToken, "uploadedPartIds": etags,
	}}
	if _, err := c.do("POST", "/rest/videos?action=finalizeUpload", fin, nil); err != nil {
		return "", err
	}

	// LinkedIn rejects posts with a video that is still processing.
	for deadline := time.Now().Add(10 * time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Second) {
		var v struct {
			Status string `json:"status"`
		}
		// the URN goes in the path fully escaped (colons as %3A)
		if _, err := c.do("GET", "/rest/videos/"+url.QueryEscape(init.Value.Video), nil, &v); err != nil {
			return "", err
		}
		switch v.Status {
		case "AVAILABLE":
			return init.Value.Video, nil
		case "PROCESSING_FAILED":
			return "", fmt.Errorf("LinkedIn could not process video %s", init.Value.Video)
		}
	}
	return "", fmt.Errorf("video %s still processing after 10 minutes", init.Value.Video)
}

type PostInput struct {
	Text         string   `json:"text" jsonschema:"post body; #hashtags become real hashtags, **bold** and *italic* become Unicode bold/italic"`
	Visibility   string   `json:"visibility,omitempty" jsonschema:"PUBLIC (default) or CONNECTIONS"`
	ImagePaths   []string `json:"image_paths,omitempty" jsonschema:"local image files to attach (jpg/png/gif); local server only"`
	ImagesBase64 []string `json:"images_base64,omitempty" jsonschema:"images to attach as base64 (jpg/png/gif, max 8MB each)"`
	ImageAlt     string   `json:"image_alt,omitempty" jsonschema:"alt text for single image"`
	VideoPath    string   `json:"video_path,omitempty" jsonschema:"local mp4 to attach (takes precedence over images/link); local server only"`
	VideoTitle   string   `json:"video_title,omitempty" jsonschema:"title shown on the video"`
	LinkURL      string   `json:"link_url,omitempty" jsonschema:"article link to attach (ignored if images given)"`
	LinkTitle    string   `json:"link_title,omitempty" jsonschema:"title for the link card"`
	LinkDesc     string   `json:"link_description,omitempty" jsonschema:"description for the link card"`
	Author       string   `json:"author,omitempty" jsonschema:"author URN, default is you; use urn:li:organization:ID for a company page"`
	Draft        bool     `json:"draft,omitempty" jsonschema:"save as draft instead of publishing"`
}

func (c *Client) CreatePost(in PostInput) (string, error) {
	author := in.Author
	if author == "" {
		author = c.tok.PersonURN
	}
	vis := strings.ToUpper(in.Visibility)
	if vis == "" {
		vis = "PUBLIC"
	}
	state := "PUBLISHED"
	if in.Draft {
		state = "DRAFT"
	}
	post := map[string]any{
		"author":     author,
		"commentary": littleText(in.Text),
		"visibility": vis,
		"distribution": map[string]any{
			"feedDistribution":               "MAIN_FEED",
			"targetEntities":                 []any{},
			"thirdPartyDistributionChannels": []any{},
		},
		"lifecycleState":            state,
		"isReshareDisabledByAuthor": false,
	}

	imgs, err := in.images()
	if err != nil {
		return "", err
	}
	switch {
	case in.VideoPath != "":
		id, err := c.uploadVideo(author, in.VideoPath)
		if err != nil {
			return "", err
		}
		post["content"] = map[string]any{"media": map[string]any{"id": id, "title": in.VideoTitle}}
	case len(imgs) == 1:
		id, err := c.uploadImage(author, imgs[0])
		if err != nil {
			return "", err
		}
		post["content"] = map[string]any{"media": map[string]any{"id": id, "altText": in.ImageAlt}}
	case len(imgs) > 1:
		var ids []map[string]any
		for _, data := range imgs {
			id, err := c.uploadImage(author, data)
			if err != nil {
				return "", err
			}
			ids = append(ids, map[string]any{"id": id})
		}
		post["content"] = map[string]any{"multiImage": map[string]any{"images": ids}}
	case in.LinkURL != "":
		art := map[string]any{"source": in.LinkURL, "title": in.LinkTitle}
		if art["title"] == "" {
			art["title"] = in.LinkURL
		}
		if in.LinkDesc != "" {
			art["description"] = in.LinkDesc
		}
		post["content"] = map[string]any{"article": art}
	}

	h, err := c.do("POST", "/rest/posts", post, nil)
	if err != nil {
		return "", err
	}
	return h.Get("X-Restli-Id"), nil
}

// Comment adds a comment to a post and returns the comment URN.
// Uses /v2: /rest/socialActions needs the partner Community Management API.
func (c *Client) Comment(postURN, text, actor string) (string, error) {
	if actor == "" {
		actor = c.tok.PersonURN
	}
	body := map[string]any{"actor": actor, "object": postURN, "message": map[string]any{"text": text}}
	var out struct {
		URN string `json:"commentUrn"`
	}
	h, err := c.do("POST", "/v2/socialActions/"+url.QueryEscape(postURN)+"/comments", body, &out)
	if err != nil {
		return "", err
	}
	if out.URN == "" {
		out.URN = fmt.Sprintf("urn:li:comment:(%s,%s)", postURN, h.Get("X-Restli-Id"))
	}
	return out.URN, nil
}

// EditPost replaces a post's text in place; reactions and comments stay.
func (c *Client) EditPost(urn, text string) error {
	body := map[string]any{"patch": map[string]any{"$set": map[string]any{"commentary": littleText(text)}}}
	_, err := c.doWith("POST", "/rest/posts/"+url.QueryEscape(urn), body, nil,
		map[string]string{"X-RestLi-Method": "PARTIAL_UPDATE"})
	return err
}

func (c *Client) DeletePost(urn string) error {
	_, err := c.do("DELETE", "/rest/posts/"+url.QueryEscape(urn), nil, nil)
	return err
}

var (
	reserved = regexp.MustCompile(`[\\|{}@\[\]()<>#*_~]`)
	hashtag  = regexp.MustCompile(`#(\w+)`)
)

// littleText escapes LinkedIn "little text" reserved chars (unescaped ones truncate the post)
// and turns #word into a real hashtag.
func littleText(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range hashtag.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(reserved.ReplaceAllString(s[last:m[0]], `\$0`))
		fmt.Fprintf(&b, `{hashtag|\#|%s}`, reserved.ReplaceAllString(s[m[2]:m[3]], `\$0`))
		last = m[1]
	}
	b.WriteString(reserved.ReplaceAllString(s[last:], `\$0`))
	return b.String()
}

var (
	boldMd   = regexp.MustCompile(`\*\*([^*\n]+?)\*\*`)
	italicMd = regexp.MustCompile(`\*([^*\s][^*\n]*?)\*`)
)

// formatText turns **bold** and *italic* into Unicode math sans letters,
// since LinkedIn has no rich text.
func formatText(s string) string {
	s = boldMd.ReplaceAllStringFunc(s, func(m string) string { return styled(m[2:len(m)-2], 0x1D5D4, 0x1D5EE, 0x1D7EC) })
	return italicMd.ReplaceAllStringFunc(s, func(m string) string { return styled(m[1:len(m)-1], 0x1D608, 0x1D622, 0) })
}

func styled(s string, upper, lower, digit rune) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			r = upper + r - 'A'
		case r >= 'a' && r <= 'z':
			r = lower + r - 'a'
		case digit != 0 && r >= '0' && r <= '9':
			r = digit + r - '0'
		}
		b.WriteRune(r)
	}
	return b.String()
}
