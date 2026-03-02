package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"services/internal"
	"services/reader"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
)

func startServer(rdb *redis.Client, fp string) {
	reader := reader.NewReader(rdb, "messages")

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	http.HandleFunc("/read", func(w http.ResponseWriter, r *http.Request) {
		ctx, span := otel.Tracer("").Start(context.Background(), "read-write-file")
		defer span.End()

		log.Println("Enqueuing file to Redis...")
		if err := reader.EnqueueFile(ctx, fp); err != nil {
			span.RecordError(err)
			span.End()
			log.Fatalf("Error enqueuing file: %v", err)
		}
		log.Println("File enqueued successfully!")

		fmt.Fprintln(w, "OK")
	})

	log.Println("Proxy running on :9000")
	http.ListenAndServe(":9000", nil)
}

func main() {
	log.Println("Initializing tracer...")

	shutdown, err := internal.InitOtel(context.Background(), "reader-service")
	if err != nil {
		log.Fatalf("Failed to initialize opentelemetry: %v", err)
	}
	defer shutdown()

	log.Println("Getting env vars...")
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		log.Fatal("REDIS_ADDR environment variable is required")
	}
	redisQueue := os.Getenv("REDIS_QUEUE_NAME")
	if redisQueue == "" {
		log.Fatal("REDIS_QUEUE_NAME environment variable is required")
	}
	fp := os.Getenv("SOURCE_FILE_PATH")
	if fp == "" {
		log.Fatal("SOURCE_FILE_PATH environment variable is required")
	}

	log.Println("Creating Redis client...")
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	log.Println("Testing connectivity to Redis...")
	if err := rdb.Ping(context.TODO()).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	startServer(rdb, fp)
}
