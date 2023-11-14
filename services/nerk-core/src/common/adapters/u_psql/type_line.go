package u_psql

import "strings"

type Line string

func (l Line) IsIndex() bool {
	return strings.Contains(l.String(), "Index Scan")
}

func (l Line) IsSeqScan() bool {
	return strings.Contains(l.String(), "Seq Scan")
}

func (l Line) String() string {
	return string(l)
}
