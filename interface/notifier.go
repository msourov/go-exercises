package main

import "fmt"

type Notifier interface {
	Notify(message string) string
}

type EmailNotifier struct{}
type SMSNotifier struct{}

func (en EmailNotifier) Notify(message string) string {
	return "Sending email: " + message
}
func (sn SMSNotifier) Notify(message string) string {
	return "Sending email: " + message
}

func SendAlert(notifier Notifier, message string) {
	fmt.Println(notifier.Notify(message))
}
