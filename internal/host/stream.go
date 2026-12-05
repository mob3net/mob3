package host

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
)

// StreamResponse downloads one URL to w with the same cookie, redirect,
// mixed-content and local-network policy as FetchRequest. The body is not
// buffered and has no resource-size cap, so callers must own cancellation and
// destination cleanup. onStart, when non-nil, receives the server's total
// length once the final headers arrive, before the body is copied.
func (f *Fetcher) StreamResponse(ctx context.Context, method string, u *url.URL, w io.Writer, onStart func(total int64)) (status int, ctype string, final *url.URL, total int64, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if method == "" {
		method = http.MethodGet
	}
	if w == nil {
		return 0, "", u, 0, errors.New("download writer is nil")
	}
	meta := RequestMetaFrom(ctx)
	space := PageSpaceFrom(ctx)
	if space != nil {
		space.Local.Store(false)
	}
	var guard *localPeerGuard
	if meta.BlockLocal {
		guard = &localPeerGuard{}
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		guard.cancel = cancel
		defer cancel()
	}
	if space != nil || guard != nil {
		ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
			GotConn: func(info httptrace.GotConnInfo) {
				if info.Conn != nil && RemoteAddrLocal(info.Conn.RemoteAddr()) && space != nil {
					space.Local.Store(true)
				}
				guard.check(info)
			},
		})
	}
	if meta.BlockLocal && IsLocalURL(u) {
		return 0, "", u, 0, ErrLocalNetworkBlocked
	}
	if u, err = ApplyMixedContent(ctx, u); err != nil {
		return 0, "", u, 0, err
	}
	guard.setTarget(u)
	reqCtx := WithRequestTarget(ctx, u)
	req, e := http.NewRequestWithContext(reqCtx, method, requestURL(u).String(), nil)
	if e != nil {
		return 0, "", u, 0, e
	}
	req.Header.Set("User-Agent", f.Settings.UserAgent())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en")
	policy := cookiePolicyFor(meta)
	c := *f.Client
	c.Jar = nil
	c.CheckRedirect = f.redirectCheck(meta.BlockLocal, false, policy, guard)
	f.applyCookies(req, policy)
	resp, e := c.Do(req)
	if e != nil {
		if guard.wasBlocked() || IsLocalNetworkError(e) {
			e = ErrLocalNetworkBlocked
		}
		if IsMixedContentError(e) {
			e = ErrMixedContentBlocked
		}
		return 0, "", u, 0, e
	}
	defer resp.Body.Close()
	f.storeCookies(resp)
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL
	}
	if enc := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding"))); enc != "" && enc != "identity" && !resp.Uncompressed {
		return resp.StatusCode, resp.Header.Get("Content-Type"), final, resp.ContentLength, errors.New("unsupported Content-Encoding: " + enc)
	}
	if onStart != nil {
		onStart(resp.ContentLength)
	}
	if _, e := io.Copy(w, resp.Body); e != nil {
		return resp.StatusCode, resp.Header.Get("Content-Type"), final, resp.ContentLength, e
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), final, resp.ContentLength, nil
}

// StreamDownload streams one URL through the session HTTP client and policy.
// onStart receives the reported length before body copying begins.
func (s *Session) StreamDownload(ctx context.Context, u *url.URL, w io.Writer, onStart func(total int64)) (status int, ctype string, final *url.URL, total int64, err error) {
	if s == nil {
		return 0, "", u, 0, errors.New("host session is unavailable")
	}
	return s.fetcher().StreamResponse(ctx, http.MethodGet, u, w, onStart)
}
