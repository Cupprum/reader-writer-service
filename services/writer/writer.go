package writer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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

func (w *Writer) Dequeue(ctx context.Context, timeout time.Duration) (context.Context, string, error) {
	// BRPop returns [key, value]
	result, err := w.redisClient.BRPop(ctx, timeout, w.queueName).Result()
	if err != nil {
		return ctx, "", err
	}

	var msg Message
	// So result[1] is value from BRPop
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		return ctx, "", fmt.Errorf("failed to unmarshal message: %w", err)
	}

	propagator := otel.GetTextMapPropagator()
	extractedCtx := propagator.Extract(ctx, propagation.MapCarrier(msg.Metadata))

	return extractedCtx, msg.Payload, nil
}

func (w *Writer) WriteLine(ctx context.Context, out io.Writer, line string) error {
	_, span := otel.Tracer("").Start(ctx, "write-line")
	defer span.End()

	_, err := fmt.Fprintln(out, line)
	if err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}
