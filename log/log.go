package log

import (
	"log"
	"os"
)

var (
	Info  = log.New(os.Stderr, "[info] ", 0)
	Err   = log.New(os.Stderr, "[error] ", log.Lshortfile)
	Warn  = log.New(os.Stderr, "[warn] ", 0)
	Debug = log.New(os.Stderr, "[debug] ", log.Lshortfile)
	OK    = log.New(os.Stderr, "[ok] ", 0)
)

func init() {
	setupANSI()
}

var Loggers = []*log.Logger{
	Info,
	Err,
	Warn,
	Debug,
	OK,
}
