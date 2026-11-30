package log

import (
	"log"
	"os"

	"github.com/fatih/color"
)

var (
	Info  = log.New(os.Stderr, color.BlueString("[info] "), 0)
	Err   = log.New(os.Stderr, color.RedString("[error] "), log.Lshortfile)
	Warn  = log.New(os.Stderr, color.YellowString("[warn] "), 0)
	Debug = log.New(os.Stderr, color.MagentaString("[debug] "), 0)
	OK    = log.New(os.Stderr, color.GreenString("[ok] "), 0)
)
