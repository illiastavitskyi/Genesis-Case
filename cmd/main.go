package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"se-case/internal/database"
	"se-case/internal/githubapi"
	"se-case/internal/handlers"
	"se-case/internal/notifier"
	"se-case/internal/repository"
	"se-case/internal/scanner"
	"se-case/internal/service"
	"time"
)

func main() {
	db, err := database.DatabaseInitializer()
	if err != nil {
		log.Fatal(err)
	}

	err = database.CreateTables(db)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewSubRepository(db)
	github := githubapi.Create(os.Getenv("GITHUB_TOKEN"))

	notif, err := notifier.CreateNotifier()
	if err != nil {
		log.Fatal(err)
	}

	sv := service.NewService(repo, github, notif)
	h := handlers.CreateHandler(sv)
	handlers.RegisterRoutes(h)

	sc := scanner.NewScanner(repo, github, notif)
	go sc.Start(context.Background(), 10*time.Minute)

	log.Println("server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
