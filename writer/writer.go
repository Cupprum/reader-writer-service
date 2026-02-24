package writer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type RedisClient interface {
	BRPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
}

// Message matches the Reader's structure for JSON communication
type Message struct {
	Payload  string            `json:"payload"`
	Metadata map[string]string `json:"metadata"`
}

type Writer struct {
	redisClient RedisClient
	queueName   string
}

func NewWriter(client RedisClient, queue string) *Writer {
	return &Writer{
		redisClient: client,
		queueName:   queue,
	}
}

func (w *Writer) Dequeue(ctx context.Context, timeout time.Duration) (string, context.Context, error) {
	// BRPop returns [key, value]
	result, err := w.redisClient.BRPop(ctx, timeout, w.queueName).Result()
	if err != nil {
		return "", ctx, err
	}

	var msg Message
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		return "", ctx, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	propagator := otel.GetTextMapPropagator()
	extractedCtx := propagator.Extract(ctx, propagation.MapCarrier(msg.Metadata))

	return msg.Payload, extractedCtx, nil
}

func (w *Writer) WriteLine(ctx context.Context, out io.Writer, line string) error {
	tracer := otel.Tracer("writer-service")
	_, span := tracer.Start(ctx, "write-to-file")
	defer span.End()

	_, err := fmt.Fprintln(out, line)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

func (w *Writer) OpenOutputFile(filePath string) (*os.File, error) {
	return os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
}
