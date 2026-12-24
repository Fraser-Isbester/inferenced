// Command sample fills a ledger with made-up requests for the site's
// screenshots. The requests go through the real proxy, pricing and limits; only
// the provider's responses and the time of each request are invented.
//
// Usage: go run ./site/screenshots/sample <config.yaml>
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/Fraser-Isbester/inferenced/internal/config"
	"github.com/Fraser-Isbester/inferenced/internal/enforce"
	"github.com/Fraser-Isbester/inferenced/internal/pricing"
	"github.com/Fraser-Isbester/inferenced/internal/proxy"
	"github.com/Fraser-Isbester/inferenced/internal/store"
	"github.com/Fraser-Isbester/inferenced/internal/telemetry"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: sample <config.yaml>")
	}
	cfg, err := config.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	ledger, err := store.Open(cfg.Storage.Path)
	if err != nil {
		log.Fatal(err)
	}
	limits, err := cfg.EnforceLimits()
	if err != nil {
		log.Fatal(err)
	}

	s := &sampler{recorded: make(chan struct{}), rnd: rand.New(rand.NewSource(7))}
	sink := sinkFunc(func(e telemetry.Event) {
		e.TimestampUnixMs = s.now.UnixMilli()
		ledger.Emit(e)
		s.recorded <- struct{}{}
	})
	reg := cfg.Registry()
	gateway := proxy.New(reg, sink, proxy.Options{
		DeveloperID: cfg.Developer.ID,
		Team:        cfg.Developer.Team,
		Pricing:     pricing.NewResolver(pricing.Default()),
	})
	gateway.Transport = provider{}
	engine := enforce.NewEngine(limits, ledger.Spend, func() time.Time { return s.now })
	who := func(*http.Request) (string, string) { return cfg.Developer.ID, cfg.Developer.Team }
	s.gateway = enforce.Middleware(engine, who, reg, cfg.EnforceAction(), cfg.BlockStatus(), cfg.DowngradeRules())(gateway)

	s.run(time.Now())
	if err := ledger.Close(); err != nil {
		log.Fatal(err)
	}
}

type sinkFunc func(telemetry.Event)

func (f sinkFunc) Emit(e telemetry.Event) { f(e) }

// provider answers in place of the model APIs with the token counts the sampler
// asked for.
type provider struct{}

func (provider) RoundTrip(r *http.Request) (*http.Response, error) {
	body := fmt.Sprintf(`{"usage":{"input_tokens":%s,"output_tokens":%s}}`, r.Header.Get("X-In"), r.Header.Get("X-Out"))
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}, nil
}

type sampler struct {
	gateway  http.Handler
	recorded chan struct{} // one receive for each request that reached the ledger
	rnd      *rand.Rand
	now      time.Time
}

// run sends four working weeks of requests, then a busier today up to end.
func (s *sampler) run(end time.Time) {
	today := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())
	for back := 20; back > 0; back-- {
		day := today.AddDate(0, 0, -back)
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			continue
		}
		s.day(day.Add(9*time.Hour), day.Add(17*time.Hour), 28+s.rnd.Intn(30), nil)
	}
	s.day(today.Add(9*time.Hour), end, 150, map[int][]tool{
		40:  change("services/capture/retry.go", "7be41d0", "Retry failed captures", 482),
		118: change("services/tax/rates.go", "c09a3f2", "Cache tax rates", 485),
		149: change("services/tax/rates.go", "", "", 0),
	})
}

func (s *sampler) day(from, to time.Time, n int, work map[int][]tool) {
	for i := range n {
		s.now = from.Add(to.Sub(from) * time.Duration(i) / time.Duration(n))
		in, out := 3000+s.rnd.Intn(9000), 700+s.rnd.Intn(3600)
		switch kind := s.rnd.Intn(10); {
		case work[i] != nil || kind < 7:
			s.send("/v1/messages", "claude-opus-4-5", "claude-cli/2.0", in, out, work[i])
		case kind < 9:
			s.send("/v1/messages", "claude-haiku-4-5", "claude-cli/2.0", in/2, out/3, nil)
		default:
			s.send("/v1/chat/completions", "gpt-4o", "Cursor/2.1", in/2, out/2, nil)
		}
	}
}

// tool is a call the agent made earlier in the conversation, with its result.
type tool struct {
	name   string
	input  map[string]any
	result string
}

// change is an agent editing a file and, when sha is set, opening a pull request.
func change(file, sha, message string, pr int) []tool {
	calls := []tool{
		{"Read", map[string]any{"file_path": file}, "ok"},
		{"Edit", map[string]any{"file_path": file}, "ok"},
		{"Bash", map[string]any{"command": "go test ./..."}, "ok"},
	}
	if sha == "" {
		return calls
	}
	return append(calls,
		tool{"Bash", map[string]any{"command": fmt.Sprintf("git commit -am %q", message)}, fmt.Sprintf("[main %s] %s", sha, message)},
		tool{"Bash", map[string]any{"command": "gh pr create --fill"}, fmt.Sprintf("https://github.com/acme/checkout/pull/%d", pr)},
	)
}

func (s *sampler) send(path, model, client string, in, out int, calls []tool) {
	messages := []any{map[string]any{"role": "user", "content": "sample"}}
	for i, c := range calls {
		id := fmt.Sprintf("call_%d", i)
		messages = append(messages,
			map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "tool_use", "id": id, "name": c.name, "input": c.input}}},
			map[string]any{"role": "user", "content": []any{map[string]any{"type": "tool_result", "tool_use_id": id, "content": c.result}}},
		)
	}
	request := map[string]any{"model": model, "messages": messages}
	if calls != nil {
		request["system"] = "Working directory: /home/maya/checkout\nIs directory a git repo: yes\nCurrent branch: main\n"
	}
	body, err := json.Marshal(request)
	if err != nil {
		log.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	r.Header.Set("User-Agent", client)
	r.Header.Set("X-In", fmt.Sprint(in))
	r.Header.Set("X-Out", fmt.Sprint(out))
	w := httptest.NewRecorder()
	s.gateway.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		log.Fatalf("%s: status %d: %s", path, w.Code, w.Body)
	}
	<-s.recorded
}
