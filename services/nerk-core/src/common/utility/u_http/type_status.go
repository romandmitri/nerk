package u_http

import "net/http"

type Status int

const (
	StatusOK Status = http.StatusOK
)

func (s Status) Int() int {
	return int(s)
}
