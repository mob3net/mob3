package host

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptrace"
	"net/textproto"
	"net/url"
	"strings"
	"sync"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// uploadSource is one app-registered file reader. The token is opaque to the
// engine; the host consumes and closes the source once.
type uploadSource struct {
	mu     sync.Mutex
	reader io.ReadCloser
	seeker io.Seeker
	size   int64
}

// RegisterUpload stores one app-owned file reader under token. The host does
// not open paths; the app opens the file through its file-access boundary.
func (s *Session) RegisterUpload(token string, r io.ReadCloser, size int64) error {
	if s == nil || r == nil {
		return errors.New("upload reader is unavailable")
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return errors.New("upload token is empty")
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if s.uploads == nil {
		s.uploads = make(map[string]*uploadSource)
	}
	if _, exists := s.uploads[token]; exists {
		return errors.New("upload token already registered")
	}
	seeker, _ := r.(io.Seeker)
	s.uploads[token] = &uploadSource{reader: r, seeker: seeker, size: size}
	return nil
}

// ReadUpload reads a bounded range from one registered source without
// consuming it, for a page script slicing a selected File.
func (s *Session) ReadUpload(token string, offset, length int64) ([]byte, error) {
	if s == nil {
		return nil, errors.New("host session is unavailable")
	}
	if offset < 0 || length < 0 {
		return nil, errors.New("invalid upload range")
	}
	s.uploadMu.Lock()
	src, ok := s.uploads[token]
	s.uploadMu.Unlock()
	if !ok {
		return nil, errors.New("upload file is no longer available")
	}
	if src.seeker == nil {
		return nil, errors.New("upload source cannot seek")
	}
	if src.size >= 0 && offset > src.size {
		return nil, errors.New("upload range is out of bounds")
	}
	if src.size >= 0 && length > src.size-offset {
		return nil, errors.New("upload range is out of bounds")
	}
	src.mu.Lock()
	defer src.mu.Unlock()
	if _, err := src.seeker.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(src.reader, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// ReleaseUpload closes and drops one registered source.
func (s *Session) ReleaseUpload(token string) error {
	if s == nil {
		return nil
	}
	s.uploadMu.Lock()
	src, ok := s.uploads[token]
	if ok {
		delete(s.uploads, token)
	}
	s.uploadMu.Unlock()
	if !ok {
		return nil
	}
	return src.reader.Close()
}

func (s *Session) takeUpload(token string) (*uploadSource, bool) {
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	src, ok := s.uploads[token]
	if ok {
		delete(s.uploads, token)
	}
	return src, ok
}

// Upload streams one multipart form through the session client. Text fields
// are encoded in memory; file parts are copied from app-registered readers.
func (s *Session) Upload(ctx context.Context, req protocol.UploadRequest) (protocol.HostFetch, error) {
	if s == nil {
		return protocol.HostFetch{}, errors.New("host session is unavailable")
	}
	sources := make(map[string]*uploadSource, len(req.Files))
	closeSources := func() {
		for _, src := range sources {
			_ = src.reader.Close()
		}
	}
	for _, file := range req.Files {
		src, ok := s.takeUpload(file.Token)
		if !ok {
			closeSources()
			return protocol.HostFetch{}, errors.New("upload file is no longer available")
		}
		sources[file.Token] = src
	}
	defer closeSources()

	space := protocol.PageSpaceFrom(ctx)
	if space == nil {
		space = &protocol.PageSpace{}
		ctx = protocol.WithPageSpace(ctx, space)
	}
	meta := protocol.RequestMetaFrom(ctx)
	var info fetchInfo
	data, ctype, final, status, err := s.fetcher().uploadRequest(ctx, req, sources, &info)
	if err != nil {
		return protocol.HostFetch{}, err
	}
	local := false
	if final != nil {
		local = IsLocalHost(final.Hostname()) || (space.Local.Load() && !RequestUsesProxy(final.String()))
	}
	if final != nil && meta.EntryID != 0 && meta.Kind == "doc" {
		s.attest(meta.EntryID, final.String())
	}
	return protocol.HostFetch{
		Data: data, ContentType: ctype, FinalURL: final, Status: status, PageLocal: local,
		Download: info.download, DownloadName: info.downloadName,
	}, nil
}

func (f *Fetcher) uploadRequest(ctx context.Context, req protocol.UploadRequest, sources map[string]*uploadSource, info *fetchInfo) (data []byte, ctype string, final *url.URL, status int, err error) {
	u, err := url.Parse(req.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, "", u, 0, errors.New("upload URL must be http or https")
	}
	method := req.Method
	if method == "" {
		method = http.MethodPost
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
		f.RecordBlocked(meta.Gen, method, u, meta.Kind, ErrLocalNetworkBlocked)
		return nil, "", u, 0, ErrLocalNetworkBlocked
	}
	if u, err = ApplyMixedContent(ctx, u); err != nil {
		f.RecordBlocked(meta.Gen, method, u, meta.Kind, err)
		return nil, "", u, 0, err
	}
	guard.setTarget(u)

	pr, pw := io.Pipe()
	defer pr.Close()
	mw := multipart.NewWriter(pw)
	bodyType := mw.FormDataContentType()
	go func() {
		err := writeMultipart(mw, req, sources)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()

	reqCtx := WithRequestTarget(ctx, u)
	httpReq, e := http.NewRequestWithContext(reqCtx, method, requestURL(u).String(), pr)
	if e != nil {
		return nil, "", u, 0, e
	}
	httpReq.Header.Set("User-Agent", f.Settings.UserAgent())
	httpReq.Header.Set("Accept", "text/html,application/xhtml+xml,text/css;q=0.9,image/*;q=0.8,*/*;q=0.5")
	httpReq.Header.Set("Accept-Language", "en")
	httpReq.Header.Set("Content-Type", bodyType)
	if meta.Origin != "" {
		httpReq.Header.Set("Origin", meta.Origin)
	}

	var reqID int
	var resultURL, resultType string
	var resultHeaders []protocol.Header
	if meta.Kind != "" {
		reqID, _ = f.Requests.Start(meta.Gen, method, u.String(), meta.Kind)
	}
	defer func() {
		if reqID != 0 {
			f.Requests.FinishResult(reqID, meta.Gen, RequestResult{
				Status: status, Size: len(data), Err: err,
				FinalURL: resultURL, ContentType: resultType, Headers: resultHeaders,
			})
		}
	}()

	policy := cookiePolicyFor(meta)
	c := *f.Client
	c.Jar = nil
	c.CheckRedirect = f.redirectCheck(meta.BlockLocal, meta.PageSecure && meta.Kind != "" && meta.Kind != "doc", policy, guard)
	f.applyCookies(httpReq, policy)
	resp, e := c.Do(httpReq)
	if e != nil {
		if guard.wasBlocked() || IsLocalNetworkError(e) {
			e = ErrLocalNetworkBlocked
		}
		if IsMixedContentError(e) {
			e = ErrMixedContentBlocked
		}
		return nil, "", u, 0, e
	}
	defer resp.Body.Close()
	f.storeCookies(resp)
	if resp.Request != nil && resp.Request.URL != nil {
		resultURL = resp.Request.URL.String()
		final = resp.Request.URL
	}
	resultType = resp.Header.Get("Content-Type")
	resultHeaders = logResponseHeaders(resp.Header)
	if enc := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding"))); enc != "" && enc != "identity" && !resp.Uncompressed {
		return nil, "", u, resp.StatusCode, errors.New("unsupported Content-Encoding: " + enc)
	}

	var prefix []byte
	download, name, sniff := classifyDocumentHeaders(resultType, resp.Header.Get("Content-Disposition"))
	if sniff {
		prefix, e = io.ReadAll(io.LimitReader(resp.Body, documentSniffBytes))
		if e != nil {
			return nil, "", u, resp.StatusCode, e
		}
		if !documentPrefix(prefix, documentMediaType(resultType) == "") {
			download = true
		}
	}
	info.download = download
	info.downloadName = name
	if download {
		if info.downloadName == "" && final != nil {
			info.downloadName = downloadNameFromURL(final)
		}
		return nil, resultType, final, resp.StatusCode, nil
	}
	limit := int64(maxResourceSize + 1 - len(prefix))
	b, e := io.ReadAll(io.LimitReader(resp.Body, limit))
	if e != nil {
		return nil, "", u, resp.StatusCode, e
	}
	if len(prefix) > 0 {
		b = append(prefix, b...)
	}
	if len(b) > maxResourceSize {
		return nil, "", u, resp.StatusCode, ErrResourceTooLarge
	}
	return b, resultType, final, resp.StatusCode, nil
}

func writeMultipart(mw *multipart.Writer, req protocol.UploadRequest, sources map[string]*uploadSource) error {
	for _, field := range req.Fields {
		if err := mw.WriteField(field.Name, field.Value); err != nil {
			return err
		}
	}
	for _, file := range req.Files {
		src, ok := sources[file.Token]
		if !ok {
			return errors.New("upload file is no longer available")
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
			"name": file.Field, "filename": file.Name,
		}))
		contentType := file.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		header.Set("Content-Type", contentType)
		part, err := mw.CreatePart(header)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, src.reader); err != nil {
			return err
		}
	}
	return mw.Close()
}

// compile-time check that the host session implements the optional upload port.
var _ protocol.UploadHost = (*Session)(nil)
