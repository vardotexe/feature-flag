package main

import (
	"context"
	"feature-flag/db"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	postgresURL := os.Getenv("POSTGRES_URL")
	if postgresURL == "" {
		log.Fatal("POSTGRES_URL environment variable is not set")
	}

	dbConn, err := db.NewPostgresConnection(ctx, postgresURL)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}
	defer dbConn.Close(ctx)

	// Start listening to the events channel
	_, err = dbConn.Exec(ctx, "LISTEN events")
	if err != nil {
		log.Fatal("Failed to execute LISTEN command: ", err)
	}
	log.Println("Listening for feature flag changes on channel: events")

	// Continuously wait for notifications
	for {
		notification, err := dbConn.WaitForNotification(ctx)
		if err != nil {
			// Check if context was cancelled
			if ctx.Err() != nil {
				log.Println("Context cancelled, shutting down listener...")
				return
			}
			log.Printf("Error waiting for notification: %v\n", err)
			continue
		}

		// Process the notification
		log.Printf("Received notification - Channel: %s, Payload: %s\n",
			notification.Channel,
			notification.Payload)
	}
}
