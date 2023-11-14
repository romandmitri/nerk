package u_color

import (
	"fmt"
	"regexp"
	"unicode/utf8"
)

func CliColor(c Color, input string) string {
	return c.GetInfo().ColorCli + input + CliReset
}

func CliColorFunc(c Color) func(string) string {
	return func(input string) string {
		return CliColor(c, input)
	}
}

func CliBlue(input string) string         { return CliColor(ColorBlue, input) }
func CliBlueLight(input string) string    { return CliColor(ColorBlueLight, input) }
func CliCyan(input string) string         { return CliColor(ColorCyan, input) }
func CliCyanLight(input string) string    { return CliColor(ColorCyanLight, input) }
func CliGreen(input string) string        { return CliColor(ColorGreen, input) }
func CliGreenLight(input string) string   { return CliColor(ColorGreenLight, input) }
func CliGrey(input string) string         { return CliColor(ColorGrey, input) }
func CliMagenta(input string) string      { return CliColor(ColorMagenta, input) }
func CliMagentaLight(input string) string { return CliColor(ColorMagentaLight, input) }
func CliRed(input string) string          { return CliColor(ColorRed, input) }
func CliRedLight(input string) string     { return CliColor(ColorRedLight, input) }
func CliYellow(input string) string       { return CliColor(ColorYellow, input) }
func CliYellowLight(input string) string  { return CliColor(ColorYellowLight, input) }

// Improves benchmark performance (of func CliLength) to bake variable into package.
var cliLengthRegexp = regexp.MustCompile("\u001B\\[([0-9]*;)*[0-9]*m")

// CliLength gets output length of color-encoded string.
func CliLength(input string) int {
	strip := cliLengthRegexp.ReplaceAllString(input, "")
	return utf8.RuneCountInString(strip)
}

func CliSample() []string {
	var out []string
	for _, info := range colorInfoList {
		out = append(out, fmt.Sprintf(`c[%s]`,
			CliColor(info.Color, info.Color.String()),
		))
	}
	return out
}
