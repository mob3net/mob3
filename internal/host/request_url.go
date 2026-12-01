package host

import (
	"net/url"
	"strings"
)

// requestURL returns u with bytes that cannot appear raw in an HTTP request
// target percent-encoded. Servers sometimes send a redirect Location whose
// query holds a literal space (a space-separated OAuth scope, for example).
// Browsers encode it before requesting, but net/http writes URL.RawQuery
// verbatim, so the request line would be malformed and the server would answer
// 400. The original URL is not modified.
func requestURL(u *url.URL) *url.URL {
	if u == nil || !strings.ContainsAny(u.RawQuery, " \t\r\n") {
		return u
	}
	c := *u
	c.RawQuery = strings.NewReplacer(" ", "%20", "\t", "%09", "\r", "%0D", "\n", "%0A").Replace(c.RawQuery)
	return &c
}
