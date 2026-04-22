package logger

import (
    "log"
    "os"
    "time"
)

var (
    Info  *log.Logger
    Error *log.Logger
)

func Init() {
    os.MkdirAll("logs", os.ModePerm)

    filename := "logs/" + time.Now().Format("2006-01-02") + ".log"
    file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
    if err != nil {
        log.Fatal("Не удалось открыть файл логов:", err)
    }

    Info = log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
    Error = log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
}
