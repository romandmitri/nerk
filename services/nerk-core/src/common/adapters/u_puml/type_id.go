package u_puml

import "regexp"

type Id string

var RegexId = regexp.MustCompile("[^a-zA-Z0-9_]")

func IdNew(in string) Id {
	return Id(RegexId.ReplaceAllString(in, ""))
}

func (id Id) String() string {
	return string(id)
}
