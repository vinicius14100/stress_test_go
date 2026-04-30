package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	status int
	err    error
}

type report struct {
	url         string
	total       int
	concurrency int

	startedAt time.Time
	endedAt   time.Time

	totalDone  int64
	total200   int64
	statusMu   sync.Mutex
	statusDist map[int]int64

	errorMu   sync.Mutex
	errorDist map[string]int64
}

func newReport(u string, total, conc int) *report {
	return &report{
		url:         u,
		total:       total,
		concurrency: conc,
		statusDist:  make(map[int]int64),
		errorDist:   make(map[string]int64),
	}
}

func (r *report) add(res result) {
	atomic.AddInt64(&r.totalDone, 1)

	if res.err != nil {
		r.errorMu.Lock()
		r.errorDist[res.err.Error()]++
		r.errorMu.Unlock()
		return
	}

	if res.status == http.StatusOK {
		atomic.AddInt64(&r.total200, 1)
	}

	r.statusMu.Lock()
	r.statusDist[res.status]++
	r.statusMu.Unlock()
}

func (r *report) print() {
	totalTime := r.endedAt.Sub(r.startedAt)

	fmt.Println("================= RELATORIO =================")
	fmt.Printf("URL: %s\n", r.url)
	fmt.Printf("Tempo total: %s\n", totalTime)
	fmt.Printf("Total de requests (esperado): %d\n", r.total)
	fmt.Printf("Total de requests (realizado): %d\n", atomic.LoadInt64(&r.totalDone))
	fmt.Printf("Concorrencia: %d\n", r.concurrency)
	fmt.Println("---------------------------------------------")
	fmt.Printf("Status 200: %d\n", atomic.LoadInt64(&r.total200))

	r.statusMu.Lock()
	keys := make([]int, 0, len(r.statusDist))
	for k := range r.statusDist {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	if len(keys) > 0 {
		fmt.Println("Distribuicao de status HTTP:")
		for _, k := range keys {
			fmt.Printf("  %d: %d\n", k, r.statusDist[k])
		}
	}
	r.statusMu.Unlock()

	r.errorMu.Lock()
	if len(r.errorDist) > 0 {
		fmt.Println("---------------------------------------------")
		fmt.Println("Distribuicao de erros (sem status HTTP):")

		errKeys := make([]string, 0, len(r.errorDist))
		for k := range r.errorDist {
			errKeys = append(errKeys, k)
		}
		sort.Strings(errKeys)
		for _, k := range errKeys {
			fmt.Printf("  %s: %d\n", k, r.errorDist[k])
		}
	}
	r.errorMu.Unlock()

	fmt.Println("=============================================")
}

func validateArgs(rawURL string, total, conc int) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("parametro --url e obrigatorio")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return "", fmt.Errorf("--url invalida: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("--url deve comecar com http:// ou https://")
	}
	if total <= 0 {
		return "", fmt.Errorf("--requests deve ser > 0")
	}
	if conc <= 0 {
		return "", fmt.Errorf("--concurrency deve ser > 0")
	}
	if conc > total {
		conc = total
	}
	return parsed.String(), nil
}

func worker(ctx context.Context, client *http.Client, jobs <-chan struct{}, out chan<- result, target string) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-jobs:
			if !ok {
				return
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
			if err != nil {
				out <- result{err: err}
				continue
			}

			resp, err := client.Do(req)
			if err != nil {
				out <- result{err: err}
				continue
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()

			out <- result{status: resp.StatusCode}
		}
	}
}

func run(target string, total, conc int) (*report, error) {
	ctx := context.Background()

	jobs := make(chan struct{})
	results := make(chan result, conc*2)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	rep := newReport(target, total, conc)
	rep.startedAt = time.Now()

	var wg sync.WaitGroup
	wg.Add(conc)
	for i := 0; i < conc; i++ {
		go func() {
			defer wg.Done()
			worker(ctx, client, jobs, results, target)
		}()
	}

	go func() {
		for i := 0; i < total; i++ {
			jobs <- struct{}{}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for res := range results {
		rep.add(res)
	}

	rep.endedAt = time.Now()
	return rep, nil
}

func main() {
	rawURL := flag.String("url", "", "URL do servico a ser testado")
	total := flag.Int("requests", 0, "Numero total de requisicoes")
	conc := flag.Int("concurrency", 1, "Numero de chamadas simultaneas")

	flag.Parse()

	normalizedURL, err := validateArgs(*rawURL, *total, *conc)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.Usage()
		os.Exit(2)
	}

	if *conc > *total {
		*conc = *total
	}

	rep, err := run(normalizedURL, *total, *conc)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	rep.print()
}
