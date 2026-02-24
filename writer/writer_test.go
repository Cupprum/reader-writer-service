package writer

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
)

func TestWriteLine(t *testing.T) {
	db, _ := redismock.NewClientMock()
	queueName := "test_messages"

	w := NewWriter(db, queueName)

	buf := new(bytes.Buffer)
	err := w.WriteLine(context.Background(), buf, "test line")
	if err != nil {
		t.Fatalf("WriteLine failed: %v", err)
	}

	if buf.String() != "test line\n" {
		t.Fatalf("Expected 'test line\\n', got %q", buf.String())
	}
}

func TestDequeue(t *testing.T) {
	db, mock := redismock.NewClientMock()
	ctx := context.TODO()
	queueName := "test_messages"
	w := NewWriter(db, queueName)

	mock.ExpectBRPop(1*time.Second, queueName).SetVal([]string{queueName, `{"payload":"line1","metadata":{}}`})

	line, _, err := w.Dequeue(ctx, 1*time.Second)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if line != "line1" {
		t.Errorf("Expected 'line1', got %s", line)
	}
}
