package reader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/redis/go-redis/v9"
)

// RedisClient interface allows us to mock Redis in tests
type RedisClient interface {
	LPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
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
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()

		err := p.redisClient.LPush(ctx, p.queueName, line).Err()
		if err != nil {
			return fmt.Errorf("failed to push to redis: %w", err)
		}
	}

	return scanner.Err()
}
