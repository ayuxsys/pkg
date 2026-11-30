package log

import (
	"log"
	"os"

	"github.com/fatih/color"
	"golang.org/x/term"
)

var (
	Info  = log.New(os.Stderr, color.BlueString("[info] "), 0)
	Err   = log.New(os.Stderr, color.RedString("[error] "), log.Lshortfile)
	Warn  = log.New(os.Stderr, color.YellowString("[warn] "), 0)
	Debug = log.New(os.Stderr, color.MagentaString("[debug] "), 0)
	OK    = log.New(os.Stderr, color.GreenString("[ok] "), 0)
)

func init() {
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		// stderr is redirected remove ansii colors
		Info.SetPrefix("[info] ")
		Err.SetPrefix("[error] ")
		Warn.SetPrefix("[warn] ")
		Debug.SetPrefix("[debug] ")
		OK.SetPrefix("[ok] ")
	}
}
