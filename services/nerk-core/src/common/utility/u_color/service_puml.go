package u_color

import (
	"fmt"
)

func PumlColor(c Color, input string) string {
	return fmt.Sprintf(`<color:%s>%s</color>`, c.Info().ColorPuml, input)
}

func PumlBlue(input string) string         { return PumlColor(ColorBlue, input) }
func PumlBlueLight(input string) string    { return PumlColor(ColorBlueLight, input) }
func PumlCyan(input string) string         { return PumlColor(ColorCyan, input) }
func PumlCyanLight(input string) string    { return PumlColor(ColorCyanLight, input) }
func PumlGreen(input string) string        { return PumlColor(ColorGreen, input) }
func PumlGreenLight(input string) string   { return PumlColor(ColorGreenLight, input) }
func PumlGrey(input string) string         { return PumlColor(ColorGrey, input) }
func PumlMagenta(input string) string      { return PumlColor(ColorMagenta, input) }
func PumlMagentaLight(input string) string { return PumlColor(ColorMagentaLight, input) }
func PumlRed(input string) string          { return PumlColor(ColorRed, input) }
func PumlRedLight(input string) string     { return PumlColor(ColorRedLight, input) }
func PumlYellow(input string) string       { return PumlColor(ColorYellow, input) }
func PumlYellowLight(input string) string  { return PumlColor(ColorYellowLight, input) }
