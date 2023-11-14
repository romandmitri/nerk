package u_url

import (
	"net/url"
	"strings"
)

type Url string

func (u Url) Append(key string, value string) Url {

	if !strings.Contains(u.String(), "?") {
		u += "?"
	} else {
		u += "&"
	}

	// https://golang.cafe/blog/how-to-url-encode-string-in-golang-example.html
	params := url.Values{}
	params.Add(key, value)

	u += Url(params.Encode())
	return u
}

func (u Url) String() string {
	return string(u)
}
