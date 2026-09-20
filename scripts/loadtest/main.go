package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Lightweight load harness for TrustLayerOS.
// Targets (default): 50 RPS sustained for 30s against /v1/sessions list + /health.
//
//	go run ./scripts/loadtest -base http://127.0.0.1:8080 -key tl_public_... -rps 50 -dur 30s
//	go run ./scripts/loadtest -burst 200   # optional 5s burst after sustained
func main() {
	base := flag.String("base", "http://127.0.0.1:8080", "API base URL")
	key := flag.String("key", os.Getenv("TRUSTLAYER_LOADTEST_KEY"), "Bearer API key")
	rps := flag.Int("rps", 50, "sustained requests per second")
	burst := flag.Int("burst", 0, "optional burst RPS for 5s after sustained (0 = skip)")
	dur := flag.Duration("dur", 30*time.Second, "sustained duration")
	path := flag.String("path", "/v1/sessions?limit=1", "authenticated path to hit")
	flag.Parse()

	if *key == "" {
		fmt.Fprintln(os.Stderr, "missing -key or TRUSTLAYER_LOADTEST_KEY")
		os.Exit(2)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	fmt.Printf("warmup health…\n")
	if err := ping(client, *base+"/health"); err != nil {
		fmt.Fprintf(os.Stderr, "health failed: %v\n", err)
		os.Exit(1)
	}
	if err := ping(client, *base+"/ready"); err != nil {
		fmt.Fprintf(os.Stderr, "ready failed: %v (continuing)\n", err)
	}

	fmt.Printf("sustained %d RPS for %s on %s%s\n", *rps, *dur, *base, *path)
	s := runLoad(client, *base+*path, *key, *rps, *dur)
	printStats("sustained", s)

	if *burst > 0 {
		fmt.Printf("burst %d RPS for 5s\n", *burst)
		b := runLoad(client, *base+*path, *key, *burst, 5*time.Second)
		printStats("burst", b)
	}

	fmt.Println("budgets (from docs/ops/slo.md): p95 list/sessions ≤500ms for this harness")
	if s.p95() > 500*time.Millisecond {
		fmt.Fprintf(os.Stderr, "WARN: sustained p95 %s exceeds 500ms budget\n", s.p95())
		os.Exit(1)
	}
}

type stats struct {
	ok, fail atomic.Int64
	latMu    sync.Mutex
	lats     []time.Duration
}

func (s *stats) add(d time.Duration, err error) {
	if err != nil {
		s.fail.Add(1)
		return
	}
	s.ok.Add(1)
	s.latMu.Lock()
	s.lats = append(s.lats, d)
	s.latMu.Unlock()
}

func (s *stats) p95() time.Duration {
	s.latMu.Lock()
	defer s.latMu.Unlock()
	if len(s.lats) == 0 {
		return 0
	}
	cp := append([]time.Duration(nil), s.lats...)
	for i := 1; i < len(cp); i++ {
		j := i
		for j > 0 && cp[j-1] > cp[j] {
			cp[j-1], cp[j] = cp[j], cp[j-1]
			j--
		}
	}
	idx := int(float64(len(cp)-1) * 0.95)
	return cp[idx]
}

func printStats(label string, s *stats) {
	ok, fail := s.ok.Load(), s.fail.Load()
	total := ok + fail
	fmt.Printf("[%s] ok=%d fail=%d total=%d p95=%s\n", label, ok, fail, total, s.p95())
}

func runLoad(client *http.Client, url, key string, rps int, dur time.Duration) *stats {
	s := &stats{}
	interval := time.Second / time.Duration(rps)
	if interval <= 0 {
		interval = time.Millisecond
	}
	deadline := time.Now().Add(dur)
	var wg sync.WaitGroup
	for time.Now().Before(deadline) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			req, _ := http.NewRequest(http.MethodGet, url, nil)
			req.Header.Set("Authorization", "Bearer "+key)
			resp, err := client.Do(req)
			if err != nil {
				s.add(time.Since(start), err)
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 400 {
				s.add(time.Since(start), fmt.Errorf("status %d", resp.StatusCode))
				return
			}
			s.add(time.Since(start), nil)
		}()
		time.Sleep(interval)
	}
	wg.Wait()
	return s
}

func ping(client *http.Client, url string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
