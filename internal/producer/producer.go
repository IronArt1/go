package producer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"restapi/internal/models"
	"strconv"

	kafka "github.com/twmb/franz-go/pkg/kgo"
)

func SendMessage(teachers []models.Teacher, queue string) error {
	ctx := context.Background()
	topic := "teacher-saving-queue"
	producerId := strconv.FormatInt(int64(os.Getpid()), 10)

	client, err := kafka.NewClient(
		kafka.SeedBrokers("localhost:9092"),
		kafka.TransactionalID(producerId),
		kafka.DefaultProduceTopic(topic),
		kafka.RequiredAcks(kafka.AllISRAcks()),
	)
	if err != nil {
		log.Fatalln("Error creating Kafka client:", err)
	}

	defer client.Close()

	err = client.BeginTransaction()
	if err != nil {
		log.Fatalln("Couldn't start transaction:", err)
	}

	log.Println("A transaction has been started!")
	for _, teacher := range teachers {
		jsonTeacher, err := json.Marshal(teacher)
		if err != nil {
			rollback(ctx, client)
			return err
		}
		record := kafka.SliceRecord(jsonTeacher)
		result := client.ProduceSync(ctx, record)
		if result.FirstErr() != nil {
			err := errors.New("Failed to send message, aborting transaction...")
			rollback(ctx, client)
			return err
		}
		log.Println("Message sent:", teacher)
	}

	err = client.EndTransaction(ctx, kafka.TryCommit)
	if err != nil {
		rollback(ctx, client)
		return err
	}

	log.Println("A transaction has been committed successfully")

	return nil
}

func rollback(ctx context.Context, client *kafka.Client) {
	err := client.AbortBufferedRecords(ctx)
	if err != nil {
		fmt.Println("error aborting buffered records:", err)
		return
	}

	err = client.EndTransaction(ctx, kafka.TryAbort)
	if err != nil {
		fmt.Println("error rolling back transaction:", err)
		return
	}

	fmt.Println("Transaction rolled back")
}
