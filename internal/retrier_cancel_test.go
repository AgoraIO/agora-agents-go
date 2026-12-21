package internal

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRetrierCancelDuringBackoffReturnsImmediately proves that cancelling the
// request context while the retrier waits out a Retry-After back-off aborts the
// wait at once, returns the context error and issues no further attempt.
func TestRetrierCancelDuringBackoffReturnsImmediately(t *testing.T) {
	var calls atomic.Int32
	firstResponse := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			defer close(firstResponse)
		}
		// 30s back-off: far longer than the test may take.
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	go func() {
		<-firstResponse
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	retrier := NewRetrier(WithMaxAttempts(3))
	start := time.Now()
	response, err := retrier.Run(server.Client().Do, request, nil)
	elapsed := time.Since(start)

	assert.Nil(t, response)
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "want context.Canceled, got %v", err)
	assert.Less(t, elapsed, 2*time.Second, "cancellation must not wait out the 30s Retry-After")
	assert.Equal(t, int32(1), calls.Load(), "no retry attempt may be sent after cancellation")
}

// TestRetrierDeadlineDuringBackoffReturnsDeadlineExceeded proves a context
// deadline that expires mid back-off surfaces context.DeadlineExceeded promptly.
func TestRetrierDeadlineDuringBackoffReturnsDeadlineExceeded(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	start := time.Now()
	response, err := NewRetrier(WithMaxAttempts(3)).Run(server.Client().Do, request, nil)

	assert.Nil(t, response)
	assert.True(t, errors.Is(err, context.DeadlineExceeded), "want context.DeadlineExceeded, got %v", err)
	assert.Less(t, time.Since(start), 2*time.Second)
	assert.Equal(t, int32(1), calls.Load())
}

func TestSleepContext(t *testing.T) {
	assert.NoError(t, sleepContext(context.Background(), time.Millisecond))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	assert.ErrorIs(t, sleepContext(ctx, time.Hour), context.Canceled)
	assert.Less(t, time.Since(start), time.Second)
}
