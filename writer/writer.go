package writer

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient interface {
	BRPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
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

func (w *Writer) Dequeue(ctx context.Context, timeout time.Duration) (string, error) {
	// BRPop returns [key, value]
	result, err := w.redisClient.BRPop(ctx, timeout, w.queueName).Result()
	if err != nil {
		return "", err
	}
	return result[1], nil
}

func (w *Writer) WriteLine(out io.Writer, line string) error {
	_, err := fmt.Fprintln(out, line)
	return err
}

func (w *Writer) OpenOutputFile(filePath string) (*os.File, error) {
	// Opens a file in append mode, creating it if it doesn't exist
	return os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
}
