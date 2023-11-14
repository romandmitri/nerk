package u_log

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_json"
	"net/http"
	"sort"
	"strings"
)

type DetailsTerm interface {
	LogTerm(u_color.Color) string
}

func (d Details) LogTerm(color u_color.Color) string {

	outList := make([]string, 0)

	c := u_color.CliColorFunc(color)

	for key, value := range d {
		out := ""
		if v, ok := value.(DetailsTerm); ok {
			out = v.LogTerm(color)
		} else if v, ok := value.(Details); ok {
			out = v.LogTerm(color)
		} else if v, ok := value.(*http.Request); ok {
			out = LogTermHttpRequest(color, v)
		} else if v, ok := value.(error); ok {
			out = c(v.Error())
		} else if v, ok := value.(string); ok {
			out = c(v)
		} else {
			out = c(string(u_json.EncodeIndent(value)))
		}

		outList = append(outList, fmt.Sprintf("↳ %s[%s]", key, out))
	}

	sort.SliceStable(outList, func(i, j int) bool {
		return outList[i] < outList[j]
	})

	out := strings.Join(outList, "\n")
	if len(outList) > 0 {
		out = "\n" + out + "\n"
	}

	return out
}

func LogTermHttpRequest(color u_color.Color, r *http.Request) string {

	c := u_color.CliColorFunc(color)
	hm := u_http.HeaderMapFromHeaders(r.Header)

	return fmt.Sprintf(`
	Request: [%s %s%s]
	RemoteAddr: [%s]
	Headers: [%s]
`,
		u_http.Method(r.Method).ColorCli(),
		c(r.Host),
		c(r.RequestURI),
		c(r.RemoteAddr),
		hm.LogTerm(color),
	)
}
