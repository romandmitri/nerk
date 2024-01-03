package class_v2

import (
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type ValuePrinter struct {
	IsRGB bool
}

func (p *ValuePrinter) CliPixel(v Value, d int) string {
	if p.IsRGB {
		switch d {
		case 0:
			return v.CliPixelR()
		case 1:
			return v.CliPixelG()
		case 2:
			return v.CliPixelB()
		}
	}
	return v.CliPixelW()
}

func (p *ValuePrinter) CliPixelRGB(r, g, b Value) string {
	return u_color.CliRGB(int(r*255), int(g*255), int(b*255), "▓▓")
}

func (p *ValuePrinter) Print(v Value) {
	u_cli.PrintOut(p.CliPixel(v, 0))
	//u_cli.PrintOut(v.CliPixel())
	//u_cli.PrintOut(v.CliString(1))
}

func (p *ValuePrinter) PrintDepth(v Value, d int) {
	u_cli.PrintOut(p.CliPixel(v, d))
}

func (p *ValuePrinter) PrintRGB(r, g, b Value) {
	u_cli.PrintOut(p.CliPixelRGB(r, g, b))
}
