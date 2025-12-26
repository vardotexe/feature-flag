package main

import (
	"context"
	"encoding/json"
	"feature-flag/db"
	"feature-flag/models"
	"fmt"
	"log"
	"os"
	"time"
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

	featureFlagStore := db.NewFeatureStore(dbConn)
	flag, err := featureFlagStore.Create(ctx, models.FeatureFlag{
		Name:         "dark-mode",
		Status:       true,
		AllowedUsers: []string{"user-1", "user-2"},
		Percentage:   20,
	})

	if err != nil {
		log.Fatal("Failed to create feature flag: ", err)
	}

	// Pretty print as JSON
	jsonData, _ := json.MarshalIndent(flag, "", "  ")
	fmt.Println("Created feature flag:")
	fmt.Println(string(jsonData))

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for t := range ticker.C {
		flag.Percentage = 25
		flag, err = featureFlagStore.Update(ctx, *flag)
		if err != nil {
			log.Fatal("Failed to update feature flag: ", err)
		}
		fmt.Println("Updated feature flag at ", t)
	}
}
