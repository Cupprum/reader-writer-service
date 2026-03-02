package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"services/internal"
	"services/writer"

	"github.com/redis/go-redis/v9"
)

func main() {
	log.Println("Initializing tracer...")

	shutdown, err := internal.InitOtel(context.Background(), "writer-service")
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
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
	fp := os.Getenv("OUTPUT_FILE_PATH")
	if fp == "" {
		log.Fatal("OUTPUT_FILE_PATH environment variable is required")
	}

	log.Println("Creating Redis client...")
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})

	log.Println("Testing connectivity to Redis...")
	if err := rdb.Ping(context.TODO()).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	w := writer.NewWriter(rdb, redisQueue)

	log.Printf("Opening output file: %s...\n", fp)
	f, err := os.OpenFile(fp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer f.Close() // Ensure file is closed after processing

	ctx := context.Background()
	log.Println("Writer ready and listening...")
	for {
		spanCtx, line, err := w.Dequeue(ctx, 5*time.Second)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				// No messages in queue, just loop again
				continue
			}
			log.Fatalf("Error dequeing file: %v", err)
		}

		log.Printf("Appending file with line: '%v'...\n", line)
		if err := w.WriteLine(spanCtx, f, line); err != nil {
			log.Fatalf("Error writing line to file: %v", err)
		}
	}
}
