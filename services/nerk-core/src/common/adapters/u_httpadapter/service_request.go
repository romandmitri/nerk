package u_httpadapter

import (
	"io"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_log"
	"net/http"
	"time"
)

func Request(ctx u_ctx.Interface, in Instruction) *Result {

	if in.StatusOK == 0 {
		in.StatusOK = http.StatusOK
	}
	if in.Timeout == 0 {
		in.Timeout = 5 * time.Second
	}

	result := &Result{
		In: in,
	}

	request, err := http.NewRequest(in.Method.String(), in.Url, in.Body)
	u_error.Handle(err)

	for h, v := range in.Headers {
		request.Header.Set(h.String(), v)
	}

	client := &http.Client{
		Timeout: in.Timeout,
	}

	defer u_error.Recover(func(r interface{}) {
		// TODO: reidenzon - Do something!
	})

	response, err := client.Do(request)
	u_error.Handle(err)

	responseBody, err := io.ReadAll(response.Body)
	u_error.Handle(err)

	result.Response = response
	result.ResponseBody = responseBody

	if !result.IsStatusOK() {
		ctx.LogError("m_httpadapter.Request", "...response!", u_log.Details{
			"in.StatusOK":         in.StatusOK,
			"response.StatusCode": response.StatusCode,
			"result.ResponseBody": string(responseBody),
		})
	}

	return result
}
