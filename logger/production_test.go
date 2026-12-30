package logger

import (
	"bytes"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func TestLoggerOpenCloseFlushAndAppendAfterClose(t *testing.T) {
	buf := &syncBuffer{}
	wmu.Lock()
	oldWriter := Writer
	oldUseFile := useFile
	Writer = buf
	useFile = false
	wmu.Unlock()
	defer func() {
		wmu.Lock()
		Writer = oldWriter
		useFile = oldUseFile
		wmu.Unlock()
	}()

	Open(10)
	Open(10)
	Append([]byte("a\n"))
	Append([]byte("b\n"))
	Close()
	Close()
	assert.Equal(t, "a\nb\n", buf.String())

	done := make(chan struct{})
	go func() {
		Append([]byte("c\n"))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Append after Close blocked")
	}
	assert.Equal(t, "a\nb\n", buf.String())
}

func TestSpanIdConcurrent(t *testing.T) {
	const total = 100
	var wg sync.WaitGroup
	ids := make(chan string, total)
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids <- SpanId()
		}()
	}
	wg.Wait()
	close(ids)
	seen := make(map[string]struct{}, total)
	for id := range ids {
		require.NotEmpty(t, id)
		seen[id] = struct{}{}
	}
	assert.Len(t, seen, total)
}
