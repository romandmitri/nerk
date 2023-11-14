package u_psql

import (
	"nerk-core/src/common/utility/u_color"
)

type LineList []Line

func LineListFromString(in []string) LineList {
	list := make(LineList, 0, len(in))
	for _, l := range in {
		list = append(list, Line(l))
	}
	return list
}

func (ll *LineList) Append(l Line) {
	*ll = append(*ll, l)
}

func (ll LineList) LogTerm(color u_color.Color) string {

	// TODO: reidenzon - This is a shitty workaround.
	//if color == u_color.ColorCyanLight {
	//	color = u_color.ColorGreen
	//}

	//c := u_color.CliColorFunc(color)

	out := ""
	for _, l := range ll {
		lineColor := color
		if l.IsIndex() {
			lineColor = u_color.ColorGreenLight
		}
		if l.IsSeqScan() {
			lineColor = u_color.ColorRedLight
		}
		out += "\n\t" + u_color.CliColor(lineColor, l.String())
	}
	return out
}
