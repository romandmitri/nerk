package u_color

// https://www.lihaoyi.com/post/BuildyourownCommandLinewithANSIescapecodes.html

type Color string

const (
	ColorBlue         Color = "blue"
	ColorBlueLight    Color = "blue-light"
	ColorCyan         Color = "cyan"
	ColorCyanLight    Color = "cyan-light"
	ColorGreen        Color = "green"
	ColorGreenLight   Color = "green-light"
	ColorGrey         Color = "grey"
	ColorMagenta      Color = "magenta"
	ColorMagentaLight Color = "magenta-light"
	ColorRed          Color = "red"
	ColorRedLight     Color = "red-light"
	ColorYellow       Color = "yellow"
	ColorYellowLight  Color = "yellow-light"
)

// NOTE
// The following are all the same: "\033", "\u001B", "\x1B"

const (

	// TODO: reidenzon - Make this happen?! Ask team...
	//CliReset = "\033[38;5;7m\033[48;5;16m"
	//CliReset = "\033[38;5;7m"

	CliReset = "\033[0m"
)

func (c Color) String() string {
	return string(c)
}

func (c Color) Cli() string {
	return c.GetInfo().ColorCli
}

func (c Color) Puml() string {
	return c.GetInfo().ColorPuml
}

func (c Color) Web() string {
	return c.GetInfo().ColorWeb
}

func (c Color) GetInfo() ColorInfo {
	if info, ok := colorInfoMap[c]; ok {
		return info
	}
	return ColorInfo{
		ColorCli:  CliReset,
		ColorPuml: "gray",
		ColorWeb:  "black",
	}
}

type ColorInfo struct {
	Color     Color
	ColorCli  string
	ColorPuml string
	ColorWeb  string
}

var colorInfoMap = make(map[Color]ColorInfo)
var colorInfoList = []ColorInfo{
	{
		Color:     ColorBlue,
		ColorCli:  "\033[38;5;32m",
		ColorPuml: "royalblue",
		ColorWeb:  "royalblue",
	},
	{
		Color:     ColorBlueLight,
		ColorCli:  "\033[38;5;75m",
		ColorPuml: "darkblue",
		ColorWeb:  "darkblue",
	},
	{
		Color:     ColorCyan,
		ColorCli:  "\033[38;5;37m",
		ColorPuml: "darkcyan",
		ColorWeb:  "darkcyan",
	},
	{
		Color:     ColorCyanLight,
		ColorCli:  "\033[38;5;44m",
		ColorPuml: "DeepSkyBlue",
		ColorWeb:  "#00769B",
	},
	{
		Color:     ColorGreen,
		ColorCli:  "\033[38;5;2m",
		ColorPuml: "darkgreen",
		ColorWeb:  "darkgreen",
	},
	{
		Color:     ColorGreenLight,
		ColorCli:  "\033[38;5;10m",
		ColorPuml: "green",
		ColorWeb:  "green",
	},
	{
		Color:     ColorGrey,
		ColorCli:  "\033[38;5;240m",
		ColorPuml: "#BBB",
		ColorWeb:  "#BBB",
	},
	{
		Color:     ColorMagenta,
		ColorCli:  "\033[38;5;97m",
		ColorPuml: "darkmagenta",
		ColorWeb:  "darkmagenta",
	},
	{
		Color:     ColorMagentaLight,
		ColorCli:  "\033[38;5;13m",
		ColorPuml: "magenta",
		ColorWeb:  "magenta",
	},
	{
		Color:     ColorRed,
		ColorCli:  "\033[38;5;1m",
		ColorPuml: "darkred",
		ColorWeb:  "darkred",
	},
	{
		Color:     ColorRedLight,
		ColorCli:  "\033[38;5;9m",
		ColorPuml: "crimson",
		ColorWeb:  "crimson",
	},
	{
		Color:     ColorYellow,
		ColorCli:  "\033[38;5;3m",
		ColorPuml: "darkorange",
		ColorWeb:  "#B16100",
	},
	{
		Color:     ColorYellowLight,
		ColorCli:  "\033[38;5;11m",
		ColorPuml: "saddlebrown",
		ColorWeb:  "saddlebrown",
	},
}
