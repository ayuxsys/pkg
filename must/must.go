package must

import "github.com/ayuxsys/pkg/log"

// Eval returns v if err is nil; otherwise, it panics.
func Eval[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Panic panics if err is not nil.
func Panic(err error) {
	if err != nil {
		panic(err)
	}
}

// Warn logs err as a warning if it is not nil.
func Warn(err error) {
	if err != nil {
		log.Warn.Println(err.Error())
	}
}
