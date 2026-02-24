package reader

import (
	"context"
	"strings"
	"testing"

	"github.com/go-redis/redismock/v9"
)

func TestEnqueue(t *testing.T) {
	db, mock := redismock.NewClientMock()
	ctx := context.TODO()

	queueName := "test_messages"
	r := NewReader(db, queueName)

	input := "line1\nline2\nline3"
	reader := strings.NewReader(input)

	// Expect 3 LPUSH calls
	mock.ExpectLPush(queueName, "line1").SetVal(1)
	mock.ExpectLPush(queueName, "line2").SetVal(2)
	mock.ExpectLPush(queueName, "line3").SetVal(3)

	err := r.Enqueue(ctx, reader)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("Expected all expectations to be met, got %v", err)
	}
}
