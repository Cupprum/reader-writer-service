package reader

import (
	"context"
	"os"
	"testing"

	"github.com/go-redis/redismock/v9"
)

func TestEnqueue(t *testing.T) {
	db, mock := redismock.NewClientMock()
	queueName := "test_messages"
	r := NewReader(db, queueName)

	f, err := os.CreateTemp("", "input.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v\n", err)
	}
	defer os.Remove(f.Name())
	f.WriteString("line1\nline2\nline3")

	// Expect 3 LPUSH calls
	mock.ExpectLPush(queueName, `{"payload":"line1","metadata":{}}`).SetVal(1)
	mock.ExpectLPush(queueName, `{"payload":"line2","metadata":{}}`).SetVal(2)
	mock.ExpectLPush(queueName, `{"payload":"line3","metadata":{}}`).SetVal(3)

	err = r.EnqueueFile(context.TODO(), f.Name())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("Expected all expectations to be met, got %v", err)
	}
}
