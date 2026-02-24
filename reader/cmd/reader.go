package main

import (
	"context"
	"log"
	"os"
	"time"

	"reader"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc" // Use gRPC
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func initTracer(ctx context.Context) (func(context.Context) error, error) {
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure())
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("reader-service"),
		),
	)
	if err != nil {
		return nil, err
	}

	traceProvider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
	)
	otel.SetTracerProvider(traceProvider)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return traceProvider.Shutdown, nil
}

func main() {
	log.Println("Initializing tracer...")

	shutdown, err := initTracer(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := shutdown(ctx); err != nil {
			log.Printf("Error shutting down tracer: %v", err)
		}
	}()

	tracer := otel.Tracer("main")
	ctx, span := tracer.Start(context.Background(), "RunReaderJob")
	defer span.End()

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
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	log.Println("Testing connectivity to Redis...")
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Redis unreachable: %v", err)
	}

	r := reader.NewReader(rdb, "messages")

	log.Printf("Loading file: %s...", fp)
	f, err := r.LoadFile(ctx, fp)
	if err != nil {
		log.Fatalf("Error loading file: %v", err)
	}
	defer f.Close() // Ensure file is closed after processing

	log.Println("Enqueuing file to Redis...")
	if err := r.Enqueue(ctx, f); err != nil {
		log.Fatalf("Error enqueuing file: %v", err)
	}

	log.Println("File enqueued successfully!")
}
