package u_psql_vector

import (
	"fmt"
	"regexp"
	"strings"
)

var regexpQuery = regexp.MustCompile("[^a-zA-Z0-9 _-]")

type VectorQuery struct {
	With      string
	Rank      string
	From      string
	Where     string
	OrderBy   string
	IsInclude bool
}

func VectorQueryNew(column string, value string) VectorQuery {

	vq := VectorQuery{}

	whereParts := make([]string, 0)

	value = strings.Trim(value, " ")
	valueParts := strings.Split(value, " ")
	for _, valuePart := range valueParts {
		valuePart = strings.Trim(valuePart, " ")
		valuePart = strings.ToLower(valuePart)
		valuePart = regexpQuery.ReplaceAllString(valuePart, "")
		if len(valuePart) >= 1 {
			wherePart := fmt.Sprintf(`%s:*`, valuePart)
			whereParts = append(whereParts, wherePart)
		}
	}

	if len(whereParts) == 0 {
		vq.IsInclude = false
		return vq
	}

	vq.IsInclude = true
	vq.With = fmt.Sprintf(`WITH vector_query AS (
	SELECT unaccent('%s')::TSQUERY AS query
)`, strings.Join(whereParts, " & "))
	vq.Rank = fmt.Sprintf(`ts_rank(%s, vq.query) AS vector_rank`, column)
	vq.From = fmt.Sprintf(`vector_query vq`)
	vq.Where = fmt.Sprintf(`%s @@ vq.query`, column)
	vq.OrderBy = fmt.Sprintf(`vector_rank DESC`)

	return vq
}
