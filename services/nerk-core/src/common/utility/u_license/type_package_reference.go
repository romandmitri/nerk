package u_license

import (
	"strings"

	"nerk-core/src/common/utility/u_color"
)

// PackageReference is a simple string relevant to a ManagerType
// Examples:
// ProcessorGo has "golang.org/x/net v0.0.0-20211020060615-d418f374d309 // indirect"
// ProcessorNode has "@mui/styled-engine": "npm:@mui/styled-engine-sc@5.0.0"
type PackageReference string

func (r PackageReference) GetCliColor() string {
	return u_color.CliCyan(r.String())
}

func (r PackageReference) Split() (string, string) {
	parts := strings.SplitN(r.String(), " ", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", ""
}

func (r PackageReference) String() string {
	return string(r)
}
