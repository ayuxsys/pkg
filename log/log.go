package log

import (
	"log"
	"os"

	"github.com/fatih/color"
)

var (
	Info  = log.New(os.Stderr, color.BlueString("[info] "), log.Ldate)
	Err   = log.New(os.Stderr, color.RedString("[error] "), log.Ldate|log.Lshortfile)
	Warn  = log.New(os.Stderr, color.YellowString("[warn] "), log.Ldate|log.Lshortfile)
	Debug = log.New(os.Stderr, color.MagentaString("[debug] "), log.Ldate|log.Lshortfile)
	OK    = log.New(os.Stderr, color.GreenString("[ok] "), log.Ldate)
)
