package notifier

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

type Notifier struct {
	dialer *gomail.Dialer
	sender string
}

func CreateNotifier() (*Notifier, error) {
	port, err := strconv.Atoi(os.Getenv("NOTIFIER_PORT"))
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return &Notifier{
		dialer: gomail.NewDialer(
			os.Getenv("NOTIFIER_HOST"),
			port,
			os.Getenv("NOTIFIER_USERNAME"),
			os.Getenv("NOTIFIER_PASSWORD"),
		),
		sender: os.Getenv("NOTIFIER_SENDER"),
	}, nil
}

func (n *Notifier) SendConfirmation(email string, token string) error {

	projectUrl := os.Getenv("PROJECT_URL")

	link := fmt.Sprintf("%s/api/confirm/%s", projectUrl, token)
	m := gomail.NewMessage()
	m.SetHeader("From", n.sender)
	m.SetHeader("To", email)
	m.SetHeader("Subject", "Confirm subsription")
	m.SetBody("text/plain", fmt.Sprintf("confirm you subscription %s", link))
	return n.dialer.DialAndSend(m)

}

func (n *Notifier) SendRelease(email string, repo string, tag string) error {

	m := gomail.NewMessage()
	m.SetHeader("From", n.sender)
	m.SetHeader("To", email)
	m.SetHeader("Subject", "New release")
	m.SetBody("text/plain", fmt.Sprintf("New release in  repository %s, %s", repo, tag))
	return n.dialer.DialAndSend(m)

}
