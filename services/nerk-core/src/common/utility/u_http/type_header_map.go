package u_http

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_json"
	"net/http"
	"strings"
)

type HeaderMap map[Header]string

func HeaderMapFromHeaders(in http.Header) HeaderMap {
	hm := HeaderMap{}
	for h, _ := range in {
		v := in.Get(h)
		if len(strings.TrimSpace(v)) > 0 {
			hm[Header(h)] = v
		}
	}
	return hm
}

func (hm HeaderMap) DbTo() json.RawMessage {
	return u_json.Encode(hm)
}

func (hm HeaderMap) ListTo() HeaderValueList {
	list := make(HeaderValueList, 0)
	for h, v := range hm {
		list.Append(HeaderValue{
			Header: h,
			Value:  v,
		})
	}
	list.Sort()
	return list
}

// LogTerm implements u_log.DetailsTerm interface.
func (hm HeaderMap) LogTerm(color u_color.Color) string {

	c := u_color.CliColorFunc(color)
	hl := hm.ListTo()

	return fmt.Sprintf(`%s
`,
		func() string {
			out := ""
			for _, hv := range hl {
				out += fmt.Sprintf("\n\t\t%s: [%s]",
					hv.Header,
					c(hv.Value),
				)
			}
			return out
		}(),
	)
}

func (hm HeaderMap) Pointer() *HeaderMap {
	return &hm
}
