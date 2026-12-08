package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/host"
)

// cookieFlag collects repeated -cookie values. String stays empty so the flag
// package never prints a seeded value in usage or defaults.
type cookieFlag []string

func (c *cookieFlag) String() string { return "" }

func (c *cookieFlag) Set(value string) error {
	*c = append(*c, value)
	return nil
}

// cliCookieTarget resolves the URL that scopes -cookie values. A cookie needs
// a host, so the flag is only valid with an explicit URL argument.
func cliCookieTarget(target string, targetSet bool) (*url.URL, error) {
	if !targetSet {
		return nil, errors.New("requires a URL argument to scope the cookies")
	}
	u, err := engine.ResolveURL(target, nil)
	if err != nil {
		return nil, err
	}
	if u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("%q is not an http or https URL", target)
	}
	return u, nil
}

// parseCLICookies turns -cookie values into host-only session cookies for u.
// Each value is one NAME=VALUE pair or several separated by ';'. Errors name
// the entry and never repeat a cookie value.
func parseCLICookies(values []string, u *url.URL) ([]*http.Cookie, error) {
	out := make([]*http.Cookie, 0, len(values))
	for _, raw := range values {
		seen := 0
		for _, entry := range strings.Split(raw, ";") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			name, value, ok := strings.Cut(entry, "=")
			name = strings.TrimSpace(name)
			switch {
			case !ok:
				return nil, fmt.Errorf("entry %d has no '=' (want NAME=VALUE)", seen+1)
			case name == "":
				return nil, fmt.Errorf("entry %d has an empty name", seen+1)
			}
			c := &http.Cookie{
				Name:   name,
				Value:  strings.TrimSpace(value),
				Path:   "/",
				Secure: u.Scheme == "https",
			}
			if err := c.Valid(); err != nil {
				return nil, fmt.Errorf("%q: %w", name, err)
			}
			out = append(out, c)
			seen++
		}
		if seen == 0 {
			return nil, errors.New("empty value")
		}
	}
	return out, nil
}

// seedCLICookies stores parsed -cookie values in the parent host session after
// a profile restore, so the command line wins for this run.
func seedCLICookies(h *host.Session, u *url.URL, cookies []*http.Cookie) error {
	for _, c := range cookies {
		if !h.SetCookie(u, c) {
			return fmt.Errorf("%q was rejected (check the name prefix, value length and URL scope)", c.Name)
		}
	}
	return nil
}
