package u_httpadapter

import (
	"io"
	"nerk-core/src/common/utility/u_http"
	"time"
)

type Instruction struct {
	Headers u_http.HeaderMap
	Method  u_http.Method

	// StatusOK is expected status, ie: http.StatusOK
	StatusOK int
	Timeout  time.Duration

	Url string

	Body io.Reader
}
