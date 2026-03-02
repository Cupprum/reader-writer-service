package reader

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type RedisClient interface {
	LPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
}

type Message struct {
	Payload  string            `json:"payload"`
	Metadata map[string]string `json:"metadata"`
}

type Reader struct {
	redisClient RedisClient
	queueName   string
}

func NewReader(client RedisClient, queue string) *Reader {
	return &Reader{
		redisClient: client,
		queueName:   queue,
	}
}

func (p *Reader) EnqueueLine(ctx context.Context, l string) error {
	lineCtx, span := otel.Tracer("").Start(ctx, "enqueue-line")

	md := make(map[string]string)
	otel.GetTextMapPropagator().Inject(lineCtx, propagation.MapCarrier(md))

	msg := Message{
		Payload:  l,
		Metadata: md,
	}
	encodedMsg, err := json.Marshal(msg)
	if err != nil {
		span.RecordError(err)
		span.End()
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Push the message to Redis
	err = p.redisClient.LPush(lineCtx, p.queueName, string(encodedMsg)).Err()
	if err != nil {
		span.RecordError(err)
		span.End()
		return fmt.Errorf("failed to push to redis: %w", err)
	}

	span.End()
	return nil
}

func (p *Reader) EnqueueFile(ctx context.Context, fp string) error {
	log.Printf("Loading file: %s...\n", fp)
	f, err := os.Open(fp)
	if err != nil {
		log.Fatalf("failed to open file: %v\n", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		err = p.EnqueueLine(ctx, scanner.Text())
		if err != nil {
			log.Fatalf("failed to enqueue line: %v\n", err)
		}
	}

	return scanner.Err()
}
