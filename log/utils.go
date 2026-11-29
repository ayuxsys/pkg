package log

import "io"

// Disable redirects all loggers to io.Discard, except Err and Warn,
// effectively suppressing all log output except errors.
func Disable() {
	Info.SetOutput(io.Discard)
	OK.SetOutput(io.Discard)
	Debug.SetOutput(io.Discard)
}
