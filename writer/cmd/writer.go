package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"writer"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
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
			semconv.ServiceName("writer-service"),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	// This is critical: it tells OTEL how to read/write trace headers in maps
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}

func main() {
	ctx := context.Background()
	shutdown, err := initTracer(ctx)
	if err != nil {
		log.Fatalf("Failed to init tracer: %v", err)
	}
	defer func() {
		sdCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdown(sdCtx)
	}()

	redisAddr := os.Getenv("REDIS_ADDR")
	redisQueue := os.Getenv("REDIS_QUEUE_NAME")
	fp := os.Getenv("OUTPUT_FILE_PATH")

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	w := writer.NewWriter(rdb, redisQueue)

	f, err := w.OpenOutputFile(fp)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer f.Close()

	log.Println("Writer ready and listening...")

	for {
		line, spanCtx, err := w.Dequeue(ctx, 5*time.Second)

		if err != nil {
			if errors.Is(err, redis.Nil) {
				// No messages in queue, just loop again
				continue
			}
			log.Printf("Dequeue error: %v", err)
			continue
		}

		if err := w.WriteLine(spanCtx, f, line); err != nil {
			log.Printf("Write error: %v", err)
		}
	}
}
