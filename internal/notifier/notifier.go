package notifier

import (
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

func (n *Notifier) SendConfirmation() {

}

func (n *Notifier) SendRelease() {

}
