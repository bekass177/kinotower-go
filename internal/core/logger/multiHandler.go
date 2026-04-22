package logger

import (
    "log"
    "os"
)

func PrettyLogger() *log.Logger {
    return log.New(os.Stdout, "[GIN] ", log.Ldate|log.Ltime|log.Lshortfile)
}
