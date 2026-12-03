package log

import (
	"io"
	"os"

	"github.com/acarl005/stripansi"
	"github.com/fatih/color"
	"golang.org/x/term"
)

type StripANSIWriter struct {
	io.Writer
}

func (w StripANSIWriter) Write(p []byte) (int, error) {
	cleaned := stripansi.Strip(string(p))
	_, err := io.WriteString(w.Writer, cleaned)

	if err != nil {
		return 0, err
	}

	return len(p), nil
}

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
