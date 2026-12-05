package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/mob3net/mob3/v7/internal/host"
)

// setMCPCookie parses the set_cookie tool arguments and stores one cookie in
// the parent host session. HttpOnly and pre-navigation cookies go through this
// path because document.cookie in the engine cannot create them.
func setMCPCookie(h *host.Session, args json.RawMessage) (string, error) {
	var p struct {
		URL      string `json:"url"`
		Name     string `json:"name"`
		Value    string `json:"value"`
		Domain   string `json:"domain"`
		Path     string `json:"path"`
		Secure   bool   `json:"secure"`
		HTTPOnly bool   `json:"http_only"`
		SameSite string `json:"same_site"`
		Expires  string `json:"expires"`
		MaxAge   int    `json:"max_age"`
	}
	if err := decodeMCPArgs(args, &p); err != nil {
		return "", err
	}
	if h == nil {
		return "", errors.New("cookie store is unavailable")
	}
	u, err := parseMCPHTTPURL(p.URL)
	if err != nil {
		return "", err
	}
	if p.Name == "" {
		return "", errors.New("name is required")
	}
	c := &http.Cookie{
		Name:     p.Name,
		Value:    p.Value,
		Domain:   strings.TrimPrefix(strings.TrimSpace(p.Domain), "."),
		Path:     p.Path,
		Secure:   p.Secure,
		HttpOnly: p.HTTPOnly,
		MaxAge:   p.MaxAge,
	}
	switch strings.ToLower(strings.TrimSpace(p.SameSite)) {
	case "":
	case "lax":
		c.SameSite = http.SameSiteLaxMode
	case "strict":
		c.SameSite = http.SameSiteStrictMode
	case "none":
		c.SameSite = http.SameSiteNoneMode
	default:
		return "", errors.New("same_site must be lax, strict or none")
	}
	if c.SameSite == http.SameSiteNoneMode && !c.Secure {
		return "", errors.New("same_site none requires secure")
	}
	if p.Expires != "" {
		t, err := time.Parse(time.RFC3339, p.Expires)
		if err != nil {
			return "", fmt.Errorf("invalid expires: %w", err)
		}
		c.Expires = t
	}
	if err := c.Valid(); err != nil {
		return "", fmt.Errorf("invalid cookie: %w", err)
	}
	if !h.SetCookie(u, c) {
		return "", errors.New("cookie rejected: check the URL scope, Domain, Path, name prefix and size")
	}
	return fmt.Sprintf("set cookie %q for %s://%s", c.Name, u.Scheme, u.Host), nil
}

// mcpCookie is the JSON shape returned by the cookies tool. Values are
// included, including HttpOnly cookies, so MCP clients must be trusted.
type mcpCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Secure   bool   `json:"secure"`
	HttpOnly bool   `json:"http_only"`
	SameSite string `json:"same_site,omitempty"`
	Expires  string `json:"expires,omitempty"`
}

// listMCPCookies returns the cookies that apply to one URL as a JSON array.
func listMCPCookies(h *host.Session, args json.RawMessage) (string, error) {
	var p struct {
		URL  string `json:"url"`
		Name string `json:"name"`
	}
	if err := decodeMCPArgs(args, &p); err != nil {
		return "", err
	}
	if h == nil {
		return "", errors.New("cookie store is unavailable")
	}
	u, err := parseMCPHTTPURL(p.URL)
	if err != nil {
		return "", err
	}
	views := h.CookieViews(u)
	out := make([]mcpCookie, 0, len(views))
	for _, v := range views {
		if p.Name != "" && v.Name != p.Name {
			continue
		}
		c := mcpCookie{
			Name: v.Name, Value: v.Value, Domain: v.Domain, Path: v.Path,
			Secure: v.Secure, HttpOnly: v.HttpOnly, SameSite: v.SameSite,
		}
		if !v.Expires.IsZero() {
			c.Expires = v.Expires.UTC().Format(time.RFC3339)
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		if out[i].Domain != out[j].Domain {
			return out[i].Domain < out[j].Domain
		}
		return out[i].Path < out[j].Path
	})
	data, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func parseMCPHTTPURL(raw string) (*url.URL, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("url is required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("url must be an absolute http or https URL")
	}
	return u, nil
}
