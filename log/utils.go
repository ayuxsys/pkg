package log

import (
	"io"
)

// SetFlags overwrites the default output flags for all the logger
func SetFlags(flags int) {
	Info.SetFlags(flags)
	Err.SetFlags(flags)
	Debug.SetFlags(flags)
	Warn.SetFlags(flags)
	OK.SetFlags(flags)

}

// Disable redirects all loggers to io.Discard, except Err and Warn,
// effectively suppressing all log output except errors.
func Disable() {
	Info.SetOutput(io.Discard)
	OK.SetOutput(io.Discard)
	Debug.SetOutput(io.Discard)
}
