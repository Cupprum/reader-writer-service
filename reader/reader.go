package reader

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

func (p *Reader) LoadFile(ctx context.Context, filePath string) (*os.File, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

func (p *Reader) Enqueue(ctx context.Context, r io.Reader) error {
	tracer := otel.Tracer("reader-service")
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		childCtx, span := tracer.Start(ctx, "enqueue-line")

		line := scanner.Text()

		md := make(map[string]string)
		otel.GetTextMapPropagator().Inject(childCtx, propagation.MapCarrier(md))

		msg := Message{
			Payload:  line,
			Metadata: md,
		}
		encodedMsg, err := json.Marshal(msg)
		if err != nil {
			span.RecordError(err)
			span.End()
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		// Push the message to Redis
		err = p.redisClient.LPush(childCtx, p.queueName, string(encodedMsg)).Err()
		if err != nil {
			span.RecordError(err)
			span.End()
			return fmt.Errorf("failed to push to redis: %w", err)
		}

		span.End()
	}

	return scanner.Err()
}
