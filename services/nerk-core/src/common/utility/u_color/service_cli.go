package u_color

import (
	"fmt"
	"regexp"
	"unicode/utf8"
)

// https://www.lihaoyi.com/post/BuildyourownCommandLinewithANSIescapecodes.html
// https://stackoverflow.com/questions/4842424/list-of-ansi-color-escape-sequences
// https://github.com/termstandard/colors

// NOTE
// The following are all the same: "\033", "\u001B", "\x1B"

const (

	// TODO: reidenzon - Make this happen?! Ask team...
	//CliReset = "\033[38;5;7m\033[48;5;16m"
	//CliReset = "\033[38;5;7m"

	CliReset = "\033[0m"
)

func CliColor(c Color, input string) string {
	return c.Info().ColorCli + input + CliReset
}

func CliColorFunc(c Color) func(string) string {
	return func(input string) string {
		return CliColor(c, input)
	}
}

func CliRGB(r, g, b int, input string) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm%s\033[0m", r, g, b, input)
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
