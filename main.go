package main

import "fmt"

type Notifier interface {
	Send(user string, message string)
}

type EmailNotifier struct{}

func (e EmailNotifier) Send(user string, message string) {
	fmt.Println("Sending email to", user, ":", message)
}

type SMSNotifier struct{}

func (s SMSNotifier) Send(user string, message string) {
	fmt.Println("Sending SMS to", user, ":", message)
}

type SlackNotifier struct{}

func (s SlackNotifier) Send(user string, message string) {
	fmt.Println("Sending Slack message to", user, ", :", message)
}

type NotificationService struct {
	notifier Notifier
}

func (n NotificationService) Notify(user string, message string) {
	n.notifier.Send(user, message)
}

func main() {
	emailNotifier := NotificationService{
		notifier: EmailNotifier{},
	}
	emailNotifier.Notify("user1", "Welcome!")

	smsNotifier := NotificationService{
		notifier: SMSNotifier{},
	}
	smsNotifier.Notify("user2", "Hi")
}
