package handlers

import "net/http"

type UserInput struct {
	Email string `json:"email"`
	Repo  string `json:"string"`
}

func HandleSubscribe(w http.ResponseWriter, r *http.Request) {

}
