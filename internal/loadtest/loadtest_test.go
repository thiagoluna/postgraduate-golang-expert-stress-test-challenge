package loadtest

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunExecutesExactNumberOfRequests(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&count, 1)
	}))
	defer server.Close()

	report := Run(server.URL, 101, 7)

	assert.Equal(t, int64(101), atomic.LoadInt64(&count))
	assert.Equal(t, 101, report.TotalRequests)
	assert.Equal(t, 101, report.StatusCodes[http.StatusOK])
	assert.Equal(t, 0, report.Errors)
}

func TestRunStatusCodeDistribution(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch atomic.AddInt64(&count, 1) % 4 {
		case 0:
			w.WriteHeader(http.StatusNotFound)
		case 1:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	report := Run(server.URL, 100, 10)

	assert.Equal(t, 100, report.TotalRequests)
	assert.Equal(t, 50, report.StatusCodes[http.StatusOK])
	assert.Equal(t, 25, report.StatusCodes[http.StatusNotFound])
	assert.Equal(t, 25, report.StatusCodes[http.StatusInternalServerError])
}

func TestRunRespectsConcurrency(t *testing.T) {
	var current, max int64
	mu := sync.Mutex{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&current, 1)
		mu.Lock()
		if n > max {
			max = n
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt64(&current, -1)
	}))
	defer server.Close()

	report := Run(server.URL, 50, 5)

	assert.Equal(t, 50, report.TotalRequests)
	assert.LessOrEqual(t, max, int64(5))
}

func TestRunFollowsRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/final", http.StatusMovedPermanently)
		}
	}))
	defer server.Close()

	report := Run(server.URL, 10, 2)

	assert.Equal(t, 10, report.StatusCodes[http.StatusOK])
}

func TestRunRedirectLoopCountsLastStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	}))
	defer server.Close()

	report := Run(server.URL, 10, 2)

	assert.Equal(t, 10, report.StatusCodes[http.StatusFound])
	assert.Equal(t, 0, report.Errors)
}

func TestRunCountsConnectionErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	report := Run(url, 10, 3)

	assert.Equal(t, 10, report.TotalRequests)
	assert.Equal(t, 10, report.Errors)
	assert.Empty(t, report.StatusCodes)
}
