package log

import (
	"os"

	"github.com/fatih/color"
	"golang.org/x/term"
)

// setupANSI sets up ansii colors for colorful log output if stderr is not redirected
func setupANSI() {
	if term.IsTerminal(int(os.Stderr.Fd())) {
		Info.SetPrefix(color.BlueString("[info] "))
		Err.SetPrefix(color.RedString("[error] "))
		Warn.SetPrefix(color.YellowString("[warn] "))
		Debug.SetPrefix(color.MagentaString("[debug] "))
		OK.SetPrefix(color.GreenString("[ok] "))
	}
}
