package host

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// corsPreflight performs the OPTIONS request a browser sends before a
// cross-origin request that is not "simple", and verifies the server's
// authorization. Results are cached per origin, method, target and header set
// for a short window so a busy page does not pay for one preflight per call.
func (f *Fetcher) corsPreflight(ctx context.Context, u *url.URL, origin *url.URL, method string, headers map[string]string) error {
	originStr := protocol.OriginOf(origin).String()
	names := make([]string, 0, len(headers))
	seen := make(map[string]bool, len(headers))
	for name := range headers {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	sort.Strings(names)
	method = strings.ToUpper(method)
	key := originStr + "\x00" + method + "\x00" + u.Scheme + "://" + u.Host + u.EscapedPath() + "?" + u.RawQuery + "\x00" + strings.Join(names, ",")
	if f.preflightFresh(key) {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodOptions, requestURL(u).String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", f.Settings.UserAgent())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Origin", originStr)
	req.Header.Set("Access-Control-Request-Method", method)
	if len(names) > 0 {
		req.Header.Set("Access-Control-Request-Headers", strings.Join(names, ","))
	}
	// A preflight never carries credentials or stores cookies, and it does not
	// follow redirects: a redirection means the CORS grant does not cover the
	// requested target.
	client := *f.Client
	client.Jar = nil
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("CORS preflight failed (HTTP %d)", resp.StatusCode)
	}
	acao := resp.Header.Get("Access-Control-Allow-Origin")
	if !corsAllowed(acao, origin) {
		return fmt.Errorf("CORS preflight denied the origin")
	}
	if !listAllows(resp.Header.Get("Access-Control-Allow-Methods"), method) {
		return fmt.Errorf("CORS preflight does not allow %s", method)
	}
	if !headersAllowed(resp.Header.Get("Access-Control-Allow-Headers"), names) {
		return fmt.Errorf("CORS preflight does not allow a requested header")
	}
	f.storePreflight(key)
	return nil
}

// listAllows reports whether a comma-separated CORS list permits value.
func listAllows(list, value string) bool {
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item == "*" || strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

// headersAllowed reports whether the Allow-Headers list covers every requested
// header name.
func headersAllowed(list string, names []string) bool {
	if len(names) == 0 {
		return true
	}
	for _, name := range names {
		if !listAllows(list, name) {
			return false
		}
	}
	return true
}

const (
	preflightTTL   = 5 * time.Minute
	preflightLimit = 64
)

func (f *Fetcher) preflightFresh(key string) bool {
	if f == nil {
		return false
	}
	f.preflightMu.Lock()
	defer f.preflightMu.Unlock()
	expires, ok := f.preflights[key]
	if !ok {
		return false
	}
	if time.Now().After(expires) {
		delete(f.preflights, key)
		return false
	}
	return true
}

func (f *Fetcher) storePreflight(key string) {
	if f == nil {
		return
	}
	f.preflightMu.Lock()
	defer f.preflightMu.Unlock()
	if f.preflights == nil {
		f.preflights = make(map[string]time.Time)
	}
	now := time.Now()
	if len(f.preflights) >= preflightLimit {
		for k, expires := range f.preflights {
			if now.After(expires) {
				delete(f.preflights, k)
			}
		}
		if len(f.preflights) >= preflightLimit {
			f.preflights = make(map[string]time.Time)
		}
	}
	f.preflights[key] = now.Add(preflightTTL)
}
