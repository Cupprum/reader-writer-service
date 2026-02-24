package main

import (
	"context"
	"log"
	"os"
	"time"

	"reader"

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

	fp := os.Getenv("SOURCE_FILE_PATH")
	if fp == "" {
		log.Fatal("SOURCE_FILE_PATH environment variable is required")
	}

	log.Println("Creating Redis client...")
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	log.Println("Testing connectivity to Redis...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	r := reader.NewReader(rdb, "messages")

	log.Printf("Loading file: %s...", fp)
	f, err := r.LoadFile(context.Background(), fp)
	if err != nil {
		log.Fatalf("Error loading file: %v", err)
	}
	defer f.Close() // Ensure file is closed after processing

	log.Println("Enqueuing file to Redis...")
	if err := r.Enqueue(context.Background(), f); err != nil {
		log.Fatalf("Error enqueuing file: %v", err)
	}

	log.Println("File enqueued successfully!")
}
