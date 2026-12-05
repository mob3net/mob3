package host

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// JSFetch performs a script fetch/XHR under host policy: origin and CORS
// checks, credentials, redirects, mixed content, private networks and the
// request log all stay here.
func (f *Fetcher) JSFetch(ctx context.Context, req protocol.FetchRequest) (protocol.FetchResponse, error) {
	var out protocol.FetchResponse
	u, err := url.Parse(req.URL)
	if err != nil || u == nil {
		return out, errors.New("invalid request URL")
	}
	origin, _ := url.Parse(req.Origin)
	if origin == nil {
		return out, errors.New("cross-origin request blocked")
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	if len(req.Body) > maxResourceSize {
		return out, errors.New("request body too large")
	}
	crossOrigin := !protocol.SameOrigin(u, origin)
	headers := make(map[string]string, len(req.Headers))
	for _, h := range req.Headers {
		if h.Name == "" || isForbiddenRequestHeader(h.Name) {
			continue
		}
		headers[h.Name] = h.Value
	}
	simple := isSimpleCORSRequest(method, headers)
	needPreflight := crossOrigin && !req.NoCORS && !simple
	if crossOrigin && req.NoCORS && !simple {
		return out, errors.New("cross-origin no-cors request must be simple")
	}

	gen := f.Requests.CurrentPageGeneration()
	ctx = WithRequestMeta(ctx, gen, req.Kind)
	ctx = WithRequestPage(ctx, origin, req.PageLocal)
	ctx = WithRequestTarget(ctx, u)
	if RequestMetaFrom(ctx).BlockLocal && IsLocalURL(u) {
		f.RecordBlocked(gen, method, u, req.Kind, ErrLocalNetworkBlocked)
		return out, ErrLocalNetworkBlocked
	}
	if u, err = ApplyMixedContent(ctx, u); err != nil {
		f.RecordBlocked(gen, method, u, req.Kind, err)
		return out, err
	}
	blockLocal := RequestMetaFrom(ctx).BlockLocal
	var guard *localPeerGuard
	if blockLocal {
		guard = &localPeerGuard{}
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		guard.cancel = cancel
		defer cancel()
		ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: guard.check})
	}
	guard.setTarget(u)
	if needPreflight {
		if err := f.corsPreflight(ctx, u, origin, method, headers); err != nil {
			f.RecordBlocked(gen, method, u, req.Kind, err)
			return out, err
		}
		guard.setTarget(u)
	}
	var reqID int
	var logHeaders []protocol.Header
	start := time.Now()
	if req.Kind != "" {
		reqID, _ = f.Requests.Start(gen, method, u.String(), req.Kind)
	}
	defer func() {
		if reqID != 0 {
			f.Requests.FinishResult(reqID, gen, RequestResult{
				Status: out.Status, Size: len(out.Body), Elapsed: time.Since(start), Err: err,
				FinalURL: out.FinalURL, ContentType: out.ContentType, Headers: logHeaders,
			})
		}
	}()

	var reader io.Reader
	if len(req.Body) > 0 {
		reader = bytes.NewReader(req.Body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, requestURL(u).String(), reader)
	if err != nil {
		return out, err
	}
	httpReq.Header.Set("User-Agent", f.Settings.UserAgent())
	httpReq.Header.Set("Accept", "*/*")
	if crossOrigin && !req.NoCORS {
		httpReq.Header.Set("Origin", protocol.OriginOf(origin).String())
	}
	for k, v := range headers {
		httpReq.Header.Set(k, v)
	}
	// Never write to the session client: the redirect policy and cookies are
	// per request. Cloning keeps the shared transport (and its pooling) while
	// leaving the one shared *http.Client untouched for navigations and
	// concurrent image loads. Cross-origin and credentialless requests never
	// send or store cookies.
	useCookies := !crossOrigin && req.Credentials
	policy := cookiePolicyFor(RequestMetaFrom(ctx))
	client := *f.Client
	client.Jar = nil
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		next.URL = requestURL(next.URL)
		guard.setTarget(next.URL)
		if blockLocal && IsLocalURL(next.URL) {
			return ErrLocalNetworkBlocked
		}
		if origin.Scheme == "https" && next.URL.Scheme == "http" {
			return ErrMixedContentBlocked
		}
		if !crossOrigin && !protocol.SameOrigin(next.URL, origin) {
			return errors.New("cross-origin redirect blocked")
		}
		if useCookies {
			if next.Response != nil {
				f.storeCookies(next.Response)
			}
			f.applyCookies(next, policy)
		}
		// The dial guard and proxy decision must see the redirect target, not
		// the pre-redirect URL.
		*next = *next.WithContext(WithRequestTarget(next.Context(), next.URL))
		return nil
	}
	if useCookies {
		f.applyCookies(httpReq, policy)
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		if guard.wasBlocked() || IsLocalNetworkError(err) {
			err = ErrLocalNetworkBlocked
		}
		if IsMixedContentError(err) {
			err = ErrMixedContentBlocked
		}
		return out, err
	}
	defer resp.Body.Close()
	if useCookies {
		f.storeCookies(resp)
	}
	out.Status = resp.StatusCode
	if resp.Request != nil && resp.Request.URL != nil {
		out.FinalURL = resp.Request.URL.String()
	}
	out.ContentType = resp.Header.Get("Content-Type")
	out.Headers = responseHeaders(resp.Header, crossOrigin)
	logHeaders = logResponseHeaders(resp.Header)
	if crossOrigin && !req.NoCORS {
		acao := resp.Header.Get("Access-Control-Allow-Origin")
		if !corsAllowed(acao, origin) {
			return out, errors.New("cross-origin response blocked by CORS")
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResourceSize+1))
	if err != nil {
		return out, err
	}
	if len(data) > maxResourceSize {
		return out, ErrResourceTooLarge
	}
	out.Body = data
	return out, nil
}

func corsAllowed(header string, origin *url.URL) bool {
	allowed := strings.TrimSpace(header)
	if allowed == "*" {
		return true
	}
	return allowed != "" && strings.EqualFold(strings.TrimRight(allowed, "/"), strings.TrimRight(protocol.OriginOf(origin).String(), "/"))
}

func isSimpleCORSRequest(method string, headers map[string]string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodPost:
	default:
		return false
	}
	simple := map[string]bool{
		"accept": true, "accept-language": true, "content-language": true,
		"content-type": true, "range": true,
	}
	for k, v := range headers {
		lk := strings.ToLower(strings.TrimSpace(k))
		if !simple[lk] {
			return false
		}
		if lk == "content-type" {
			media := strings.ToLower(strings.TrimSpace(strings.Split(v, ";")[0]))
			switch media {
			case "application/x-www-form-urlencoded", "multipart/form-data", "text/plain":
			default:
				return false
			}
		}
	}
	return true
}

func isForbiddenRequestHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "accept-charset", "accept-encoding", "access-control-request-headers",
		"access-control-request-method", "connection", "content-length", "cookie",
		"cookie2", "date", "dnt", "expect", "host", "keep-alive", "origin",
		"referer", "te", "trailer", "transfer-encoding", "upgrade", "via":
		return true
	}
	return false
}

func responseHeaders(h http.Header, crossOrigin bool) []protocol.Header {
	simple := map[string]bool{
		"cache-control": true, "content-language": true, "content-length": true,
		"content-type": true, "expires": true, "last-modified": true, "pragma": true,
	}
	out := make([]protocol.Header, 0, len(h))
	for name, values := range h {
		// Set-Cookie is never visible to page script, same-origin or not.
		// Exposing it would hand HttpOnly cookie values to any script through
		// fetch or XHR and defeat the HttpOnly guarantee.
		if strings.EqualFold(name, "Set-Cookie") || strings.EqualFold(name, "Set-Cookie2") {
			continue
		}
		if crossOrigin && !simple[strings.ToLower(name)] &&
			!strings.EqualFold(name, "Access-Control-Allow-Origin") {
			continue
		}
		for _, v := range values {
			out = append(out, protocol.Header{Name: name, Value: v})
		}
	}
	return out
}
