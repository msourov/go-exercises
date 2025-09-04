package main

import (
	"fmt"
	"time"
)

type Logger interface {
	Log(message string) string
}

type ConsoleLogger struct{}
type FileLogger struct{}

func (l *ConsoleLogger) Log(message string) string {
	t := time.Now()
	return fmt.Sprintf("[Console]: %s at time %d-%02d-%02d %02d:%02d:%02d", message, t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
}

func (f *FileLogger) Log(message string) string {
	t := time.Now()
	return fmt.Sprintf("[File]: %s at time %d-%02d-%02d %02d:%02d:%02d", message, t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
}

type App struct {
	logger Logger
}
func NewApp(logger Logger) *App{
	return &App{logger: logger}
}

func (a *App) Run() {
	a.logger.Log("App is running")
}

func main() {
	cl := NewApp(&ConsoleLogger{})
	fl := NewApp(&FileLogger{})

	cl.Run()
	fl.Run()
}
