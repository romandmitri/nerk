package u_os

import (
	"fmt"
	"os"
	"strings"
)

func GetArgIndex(index int) string {
	return getArgIndex(os.Args, index)
}

func getArgIndex(args []string, index int) string {
	if len(args) > index {
		return args[index]
	}
	return ""
}

// Deprecated: TODO: reidenzon - Use flags instead!
func GetArgKeyFromList(al []string, key string) *string {
	keyPrefix := fmt.Sprintf("--%s=", key)
	for _, a := range al {
		if strings.HasPrefix(a, keyPrefix) {
			s := strings.Trim(strings.TrimPrefix(a, keyPrefix), `""`)
			return &s
		}
	}
	return nil
}
