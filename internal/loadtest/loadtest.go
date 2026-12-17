package loadtest

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// Run dispara exatamente `requests` requisições GET para a url,
// usando `concurrency` workers simultâneos, e retorna o relatório.
func Run(url string, requests, concurrency int) Report {
	if concurrency > requests {
		concurrency = requests
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = concurrency
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
		// Ao atingir o limite de redirects, contabiliza o status da última
		// resposta (ex: 302) em vez de tratar como erro sem resposta HTTP.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	jobs := make(chan int, requests)
	results := make(chan int, requests)
	for i := 0; i < requests; i++ {
		jobs <- i
	}
	close(jobs)

	start := time.Now()

	wg := sync.WaitGroup{}
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go worker(client, url, jobs, results, &wg)
	}
	wg.Wait()
	close(results)

	report := Report{
		TotalTime:   time.Since(start),
		StatusCodes: map[int]int{},
	}
	for status := range results {
		report.TotalRequests++
		if status == 0 {
			report.Errors++
			continue
		}
		report.StatusCodes[status]++
	}
	return report
}

// worker consome os jobs até o channel ser fechado e envia o status HTTP
// de cada requisição para results (0 quando a requisição falha, ex: timeout).
func worker(client *http.Client, url string, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for range jobs {
		results <- doRequest(client, url)
	}
}

func doRequest(client *http.Client, url string) int {
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}
