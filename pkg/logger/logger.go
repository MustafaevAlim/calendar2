package logger

import (
	"fmt"
	"time"
)

var logger = NewAsyncLogger()

func Error(msg string) {
	logger.Error(msg)
}

func Info(msg string) {
	logger.Info(msg)
}

func Close() error {
	logger.Close()
	return nil
}

type AsyncLogger struct {
	logs chan string
}

func NewAsyncLogger() *AsyncLogger {
	logger := &AsyncLogger{
		logs: make(chan string, 100),
	}

	go logger.write()
	return logger
}

func (l *AsyncLogger) Close() {
	close(l.logs)
}

func (l *AsyncLogger) Info(msg string) {
	l.logs <- fmt.Sprintf("%s [INFO]: %s", time.Now(), msg)
}

func (l *AsyncLogger) Error(msg string) {
	l.logs <- fmt.Sprintf("%s [ERROR]: %s", time.Now(), msg)
}

func (l *AsyncLogger) write() {
	for log := range l.logs {
		fmt.Println(log)
	}
}
