package u_cli

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_runtime"
)

func getTerminalWidth() int {

	// NOTE: There is NO $TERM in a headless environment, ie: GitLab Pipeline.
	terminalWidth := 240

	// TODO: reidenzon - Optimize this, if necessary... do NOT get every time.
	output, err := exec.Command("tput", "cols").Output()
	if err != nil {
		return terminalWidth
	}

	terminalWidth, err = strconv.Atoi(strings.Trim(string(output), "\n"))
	u_error.Handle(err)

	return terminalWidth
}

// Print prints line to terminal with decorators.
func Print(line string) {

	timeNow := time.Now()

	output := fmt.Sprintf("%s %s %s",
		PrintPadRight(16, u_color.CliGrey(timeNow.Sub(config.V.AppTimeStart).String())),
		PrintPadRight(10, u_runtime.GetMemoryAlloc()),
		line,
	)

	_, err := targetOut.WriteString(output)
	u_error.Handle(err)
}

func PrintPadLeft(pad int, input string) string {
	pad += u_int.Max(0, len(input)-u_color.CliLength(input))
	return fmt.Sprintf("%"+strconv.Itoa(pad)+"s", input)
}

func PrintPadRight(pad int, input string) string {
	pad += u_int.Max(0, len(input)-u_color.CliLength(input))
	return fmt.Sprintf("%-"+strconv.Itoa(pad)+"s", input)
}

// PrintLns is a wrapper for PrintLn function.
func PrintLns(lines []string) {
	for _, line := range lines {
		PrintLn(line)
	}
}

// PrintLn is a wrapper for Print with new line suffix.
func PrintLn(line string) {
	Print(line + "\n")
}

func PrintLnOk() {
	Print("  ↳ ")
	PrintEndOk()
}

// PrintEnd will print a simple line with a carriage return.
func PrintEnd(line string) {
	_, err := targetOut.WriteString(line + "\n")
	u_error.Handle(err)
}

func PrintEndOk()      { PrintEnd(fmt.Sprintf("[%s]", u_color.CliGreen("OK"))) }
func PrintEndMissing() { PrintEnd(fmt.Sprintf("[%s]", u_color.CliYellow("MISSING"))) }
func PrintEndFail()    { PrintEnd(fmt.Sprintf("[%s]", u_color.CliRed("FAIL"))) }

// PrintOut writes to standard output without carriage and/or prefix!
func PrintOut(line string) {
	_, err := targetOut.WriteString(line)
	u_error.Handle(err)
}

// PrintWide will print left, filler, right to fit width of the current terminal.
func PrintWide(left string, filler string, right string) {

	lengthLeft := u_color.CliLength(left)
	lengthRight := u_color.CliLength(right)
	lengthTerminal := getTerminalWidth()
	lengthFill := u_int.Max(0, lengthTerminal-(lengthLeft+lengthRight))

	output := fmt.Sprintf("%s%s%s", left, strings.Repeat(filler, lengthFill), right)

	_, err := targetOut.WriteString(output + "\n")
	u_error.Handle(err)
}
