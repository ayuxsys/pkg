package log

import "log"

// EnableTimeStamps sets timestamp flags to all the loggers
// For Debug and Err Logger an additional Lshortfile flag is added
func EnableTimeStamps() {
	for _, l := range Loggers {
		switch l {
		case Err, Debug:
			l.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
		default:
			l.SetFlags(log.Ldate | log.Ltime)
		}
	}
}
