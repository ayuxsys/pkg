package log

import (
	"fmt"
	"testing"
)

func TestFatal(t *testing.T) {
	defer func() { fmt.Println("i ran") }()
	Err.Fatal("some error")
}
