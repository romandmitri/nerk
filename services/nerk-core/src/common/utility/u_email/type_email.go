package u_email

import (
	"fmt"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_color"
	"regexp"
	"strings"
)

type Email string

func EmailString(in *string) *Email {
	if in == nil {
		return nil
	}
	return Email(strings.ToLower(*in)).Pointer()
}

func (e Email) ColorCli() string {
	return u_color.CliCyan(e.String())
}

var regexpMask = regexp.MustCompile("[^a-zA-Z0-9]")

func (e Email) Mask() EmailMasked {
	m := config.V.MailjetMask
	if m == "false" {
		return EmailMasked(e.String())
	}
	strip := regexpMask.ReplaceAllString(e.String(), "-")
	return EmailMasked(fmt.Sprintf(m, strip))
}

func (e Email) Pointer() *Email {
	return &e
}

func (e Email) String() string {
	return strings.ToLower(string(e))
}
