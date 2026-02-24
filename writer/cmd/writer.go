package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"writer"

	"github.com/redis/go-redis/v9"
)

func main() {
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
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	log.Println("Testing connectivity to Redis...")
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Redis unreachable: %v", err)
	}

	w := writer.NewWriter(rdb, redisQueue)

	// Open the file once and keep it open for appending
	log.Printf("Opening file: %s...\n", fp)
	f, err := w.OpenOutputFile(fp)
	if err != nil {
		log.Fatalf("Failed to open output file: %v", err)
	}
	defer f.Close()

	log.Printf("Writer started. Listening on queue: %s...", redisQueue)

	for {
		// Use a 5-second timeout for the block so the loop remains responsive
		line, err := w.Dequeue(context.Background(), 5*time.Second)

		if err != nil {
			if errors.Is(err, redis.Nil) {
				// No messages in queue, just loop again
				continue
			}
			log.Fatalf("Error dequeuing: %v", err)
		}

		if err := w.WriteLine(f, line); err != nil {
			log.Fatalf("Error writing to file: %v", err)
		}
	}
}
