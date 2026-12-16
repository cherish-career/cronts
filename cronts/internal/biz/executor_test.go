package biz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cherish-career/cronts/cronts/internal/constant"
)

type activeTimers struct{ TimerRepo }

func (activeTimers) FindByID(context.Context, int64) (*Timer, error) {
	return &Timer{Status: constant.Enabled.ToInt()}, nil
}

type claimedTasks struct{ TimerTaskRepo }

func (claimedTasks) Claim(context.Context, int64, int64) (bool, error) { return false, nil }

func TestSkipPreviouslyClaimedTask(t *testing.T) {
	executor := &ExecutorUseCase{timerRepo: activeTimers{}, taskRepo: claimedTasks{}}
	if err := executor.Work(context.Background(), "42_1000"); err != nil {
		t.Fatal(err)
	}
}

func TestCallbackStatus(t *testing.T) {
	for _, status := range []int{200, 204, 400, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				if status != 204 {
					_, _ = w.Write([]byte("{}"))
				}
			}))
			defer server.Close()
			var result map[string]interface{}
			err := NewHttpClient().Post(context.Background(), server.URL, nil, "test", &result)
			if (err == nil) != (status < 300) {
				t.Fatalf("HTTP %d returned %v", status, err)
			}
		})
	}
}
