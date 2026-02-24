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
	mock.ExpectLPush(queueName, `{"payload":"line1","metadata":{}}`).SetVal(1)
	mock.ExpectLPush(queueName, `{"payload":"line2","metadata":{}}`).SetVal(2)
	mock.ExpectLPush(queueName, `{"payload":"line3","metadata":{}}`).SetVal(3)

	err := r.Enqueue(ctx, reader)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("Expected all expectations to be met, got %v", err)
	}
}
