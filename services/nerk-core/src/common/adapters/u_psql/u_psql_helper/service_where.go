package u_psql_helper

import (
	"fmt"
	"strings"
)

func WhereAnyText(in []string) string {
	return fmt.Sprintf(`ANY('{%s}'::TEXT[])`, strings.Join(in, ","))
}
