package log

import (
	"log"
	"os"
	"runtime"
)

type Logger struct {
	*log.Logger
}

// hijack golang's original log package Fatal calls b/c calls 'os.Exit' internally leads to missed defer calls type shi

// Fatalf logs the formatted message and terminates the calling goroutine.
// Unlike the standard log.Fatal, it uses runtime.Goexit() instead of os.Exit(),
// allowing deferred functions in the calling goroutine to execute.
func (l *Logger) Fatalf(format string, v ...any) {
	l.Printf(format, v...)
	runtime.Goexit()
}

// Fatal logs the message and terminates the calling goroutine.
// Deferred functions in the calling goroutine are executed before termination.
func (l *Logger) Fatal(format string) {
	l.Print(format)
	runtime.Goexit()
}

var (
	Info  = &Logger{log.New(os.Stderr, "[info] ", 0)}
	Err   = &Logger{log.New(os.Stderr, "[error] ", log.Lshortfile)}
	Warn  = &Logger{log.New(os.Stderr, "[warn] ", 0)}
	Debug = &Logger{log.New(os.Stderr, "[debug] ", log.Lshortfile)}
	OK    = &Logger{log.New(os.Stderr, "[ok] ", 0)}
)

func init() {
	setupANSI()
}

var Loggers = []*Logger{
	Info,
	Err,
	Warn,
	Debug,
	OK,
}
