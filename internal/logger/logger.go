package logger

import (
	"log"
	"os"
	"strings"
)

type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

var current = Info

func init() {

	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {

	case "debug":
		current = Debug

	case "info":
		current = Info

	case "warn":
		current = Warn

	case "error":
		current = Error

	default:
		current = Info
	}
}

func Debugf(format string, args ...any) {

	if current <= Debug {
		log.Printf("[DEBUG] "+format, args...)
	}
}

func Infof(format string, args ...any) {

	if current <= Info {
		log.Printf("[INFO ] "+format, args...)
	}
}

func Warnf(format string, args ...any) {

	if current <= Warn {
		log.Printf("[WARN ] "+format, args...)
	}
}

func Errorf(format string, args ...any) {

	if current <= Error {
		log.Printf("[ERROR] "+format, args...)
	}
}