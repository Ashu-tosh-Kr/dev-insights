package database

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
)

type Service interface {
	Health() map[string]string
}

type service struct {
	db *firestore.Client
}

var (
	client     *firestore.Client
	clientOnce sync.Once
)

func New() Service {
	clientOnce.Do(func() {
		sa := option.WithCredentialsFile(os.Getenv("FIREBASE_SERIVCE_KEY_PATH"))

		var err error
		client, err = firestore.NewClient(context.Background(), "dev-insights-776d4", sa)
		if err != nil {
			log.Fatal(err)

		}
	})
	return &service{
		db: client,
	}
}

func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err := s.db.Collection("health-check").Doc("ping").Get(ctx)
	if err != nil {
		log.Fatalf("db down: %v", err)
	}

	return map[string]string{
		"message": "It's healthy",
	}
}
