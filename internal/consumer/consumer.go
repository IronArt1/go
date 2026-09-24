package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"restapi/internal/models"
	"restapi/internal/repository/sqlconnect"
	"time"

	"github.com/joho/godotenv"
	kafka "github.com/twmb/franz-go/pkg/kgo"
)

//go:embed .env
var envFile embed.FS

func loadEnvFromEmbeddedFile() {
	// Read the embedded .env file
	content, err := envFile.ReadFile(".env")
	if err != nil {
		log.Fatalf("Error reading .env file: %v", err)
	}

	// Create a temp file to load the env vars
	tempfile, err := os.CreateTemp("", ".env")
	if err != nil {
		log.Fatalf("Error creating temp .env file: %v", err)
	}
	defer os.Remove(tempfile.Name())

	// Write content of the embedded .env file to the temp file
	_, err = tempfile.Write(content)
	if err != nil {
		log.Fatalf("Error writing to temp .env file: %v", err)
	}

	err = tempfile.Close()
	if err != nil {
		log.Fatalf("Error closing temp file: %v", err)
	}

	// Load env vars from the temp file
	err = godotenv.Load(tempfile.Name())
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func main() {
	loadEnvFromEmbeddedFile()
	ctx := context.Background()
	topic := "teacher-saving-queue"
	consumerGroup := "teacher-saving-queue-group"

	consumer, err := kafka.NewClient(
		kafka.SeedBrokers("localhost:9092"),
		kafka.ConsumerGroup(consumerGroup),
		kafka.ConsumeTopics(topic),
		kafka.FetchIsolationLevel(kafka.ReadCommitted()),
		kafka.RequireStableFetchOffsets(),
	)
	if err != nil {
		log.Fatal("Error creating Kafka consumer:", err)
	}

	defer consumer.Close()

	fmt.Println("Transaction-safe consumer started...")

	for {
		fetches := consumer.PollFetches(ctx)
		if fetches.IsClientClosed() {
			break
		}

		fetches.EachPartition(func(ftp kafka.FetchTopicPartition) {
			if ftp.Err != nil {
				fmt.Println("Error in partition", ftp.Err)
				return
			}
			var teachers []models.Teacher
			for _, rec := range ftp.Records {
				if rec.Attrs.IsTransactional() && !rec.Attrs.IsControl() && rec.ProducerEpoch == -1 {
					fmt.Println("Uncommitted record, skipping...")
					continue
				}
				var teacher models.Teacher
				err = json.Unmarshal(rec.Value, &teacher)
				if err != nil {
					// here implement retry/error queue...
					// for further examination of failed JSON
					fmt.Println("Error in JSON", err)
					continue
				}

				teachers = append(teachers, teacher)
			}

			if len(teachers) > 0 {
				addedTeachers, err := sqlconnect.AddTeachersDBHandler(teachers)
				if err != nil {
					fmt.Println("Error during inserting a teacher", err)
					// return
				}
				fmt.Println("Teachers were added successfuly!", addedTeachers)
			}
		})
		time.Sleep(500 * time.Millisecond)
	}
}
