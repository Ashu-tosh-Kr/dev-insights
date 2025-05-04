package database

import (
	"context"
	"log"
	"os"
	"sync"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
)

var (
	client     *firestore.Client
	clientOnce sync.Once
)

func New() *firestore.Client {
	clientOnce.Do(func() {
		sa := option.WithCredentialsFile(os.Getenv("FIREBASE_SERIVCE_KEY_PATH"))

		var err error
		client, err = firestore.NewClient(context.Background(), "dev-insights-776d4", sa)
		if err != nil {
			log.Fatal(err)

		}
	})
	return client
}
