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
	err := w.WriteLine(context.Background(), buf, "line1")
	if err != nil {
		t.Fatalf("WriteLine failed: %v", err)
	}

	if buf.String() != "line1\n" {
		t.Fatalf("Expected 'line1\\n', got %q", buf.String())
	}
}

func TestDequeue(t *testing.T) {
	db, mock := redismock.NewClientMock()
	queueName := "test_messages"
	w := NewWriter(db, queueName)

	mock.ExpectBRPop(1*time.Second, queueName).SetVal([]string{queueName, `{"payload":"line1","metadata":{}}`})

	_, line, err := w.Dequeue(context.TODO(), 1*time.Second)
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if line != "line1" {
		t.Errorf("Expected 'line1', got %s", line)
	}
}
