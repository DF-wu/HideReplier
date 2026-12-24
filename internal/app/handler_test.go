package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DF-wu/HideReplier/internal/config"
	"github.com/DF-wu/HideReplier/internal/model"
	"github.com/DF-wu/HideReplier/internal/service"
	"go.mongodb.org/mongo-driver/bson"
)

func TestShouldServeViteStaticAssets(t *testing.T) {
	paths := []string{
		"/",
		"/assets/index-bc5c4807.js",
		"/assets/index-2bffa169.css",
		"/icon.png",
		"/thumbs/01.gif",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			if !shouldServeStatic(path) {
				t.Fatalf("expected %s to be served as a static asset", path)
			}
		})
	}
}

func TestShouldNotServeUnknownStaticPath(t *testing.T) {
	if shouldServeStatic("/HideBot/not-a-static-route") {
		t.Fatal("expected API-looking paths to stay out of static routing")
	}
}

func TestDiscordTargetsRouteRedactsWebhookURLs(t *testing.T) {
	handler := &Handler{
		config: config.Config{
			DiscordTargets: []config.DiscordTarget{
				{
					ID:         "main",
					Label:      "Main",
					WebhookURL: "https://discord.example/webhook",
					Default:    true,
				},
			},
		},
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/HideBot/discord/targets", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "webhookUrl") || recorder.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("unexpected target response: %s, headers %v", recorder.Body.String(), recorder.Header())
	}

	var targets []config.DiscordTarget
	if err := json.NewDecoder(recorder.Body).Decode(&targets); err != nil {
		t.Fatalf("decode targets: %v", err)
	}

	if len(targets) != 1 {
		t.Fatalf("expected one target, got %d", len(targets))
	}

	if targets[0].WebhookURL != "" {
		t.Fatalf("expected webhook URL to be redacted, got %s", targets[0].WebhookURL)
	}
}

func gzipBytes(t *testing.T, raw string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newTestStatic(t *testing.T) *staticHandler {
	t.Helper()
	const bundle = "console.log('bundle');"
	fsys := fstest.MapFS{
		"index.html":                {Data: []byte("<html>index</html>")},
		"assets/index-abc123.js":    {Data: []byte(bundle)},
		"assets/index-abc123.js.gz": {Data: gzipBytes(t, bundle)},
		"thumbs/01.svg":             {Data: []byte("<svg/>")},
		"icon.ico":                  {Data: []byte("ico")},
	}
	static, err := newStaticHandler(fsys)
	if err != nil {
		t.Fatalf("new static handler: %v", err)
	}
	return static
}

func TestStaticIndexServedFromMemoryWithNoCache(t *testing.T) {
	handler := &Handler{static: newTestStatic(t)}

	for _, p := range []string{"/", "/index.html"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", p, rec.Code)
		}
		if got := rec.Body.String(); got != "<html>index</html>" {
			t.Fatalf("%s: unexpected body %q", p, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != cacheNone {
			t.Fatalf("%s: expected Cache-Control %q, got %q", p, cacheNone, got)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Fatalf("%s: unexpected content type %q", p, ct)
		}
	}
}

func TestStaticHashedAssetsAreImmutableAndPrecompressed(t *testing.T) {
	handler := &Handler{static: newTestStatic(t)}

	req := httptest.NewRequest(http.MethodGet, "/assets/index-abc123.js", nil)
	req.Header.Set("Accept-Encoding", "br, gzip;q=0.9")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("expected gzip encoding, got %q", got)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Fatalf("expected Vary Accept-Encoding, got %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != cacheImmutable {
		t.Fatalf("expected immutable cache, got %q", got)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("expected javascript content type, got %q", ct)
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("body is not gzip: %v", err)
	}
	decoded, _ := io.ReadAll(zr)
	if string(decoded) != "console.log('bundle');" {
		t.Fatalf("unexpected decoded body %q", decoded)
	}

	// Clients that do not accept gzip get the plain file.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/index-abc123.js", nil))
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatal("expected identity encoding without Accept-Encoding")
	}
	if rec.Body.String() != "console.log('bundle');" {
		t.Fatalf("unexpected plain body %q", rec.Body.String())
	}
}

func TestStaticHidesGzipSiblingsAndMissingFiles(t *testing.T) {
	handler := &Handler{static: newTestStatic(t)}

	for _, p := range []string{"/assets/index-abc123.js.gz", "/assets/missing.js", "/thumbs/../index.html.gz"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: expected 404, got %d", p, rec.Code)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/icon.ico", nil))
	// The host may have /etc/mime.types with its own ico mapping; either way
	// it must not fall back to octet-stream.
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/") {
		t.Fatalf("expected ico content type, got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Cache-Control") != cacheStatic {
		t.Fatalf("expected static cache for non-hashed asset, got %q", rec.Header().Get("Cache-Control"))
	}
}

type historyStore struct {
	rows []model.StoreData
	err  error
}

func (h *historyStore) NextSerial(context.Context) (int, error) { return 42, h.err }
func (h *historyStore) InsertHistory(context.Context, model.StoreData) error {
	return nil
}
func (h *historyStore) StreamHistory(_ context.Context, limit int64, fn func(model.StoreData) error) error {
	rows := h.rows
	if limit > 0 && int64(len(rows)) > limit {
		rows = rows[int64(len(rows))-limit:]
	}
	for _, row := range rows {
		if err := fn(row); err != nil {
			return err
		}
	}
	return h.err
}

func newHistoryHandler(store service.Store) *Handler {
	return &Handler{service: service.NewDiscordService(config.Config{}, store)}
}

type slowHistoryStore struct {
	historyStore
	started chan struct{}
	release chan struct{}
}

func (s *slowHistoryStore) StreamHistory(_ context.Context, _ int64, _ func(model.StoreData) error) error {
	s.started <- struct{}{}
	<-s.release
	return nil
}

func TestHistoryStreamCapacity(t *testing.T) {
	store := &slowHistoryStore{started: make(chan struct{}, 5), release: make(chan struct{})}
	handler := newHistoryHandler(store)
	done := make(chan *httptest.ResponseRecorder, 5)
	request := func(path string) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		done <- rec
	}
	t.Cleanup(func() { close(store.release) })
	for range 4 {
		go request("/HideBot/discord")
		select {
		case <-store.started:
		case <-time.After(2 * time.Second):
			t.Fatal("expected four active streams")
		}
	}

	go request("/HideBot/discord?limit=1")
	select {
	case rec := <-done:
		var body map[string]string
		if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") != "2" ||
			json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["code"] != "history_busy" || body["error"] == "" {
			t.Fatalf("unexpected busy response: %d %v %s", rec.Code, rec.Header(), rec.Body)
		}
	case <-store.started:
		t.Fatal("unexpected fifth stream")
	case <-time.After(2 * time.Second):
		t.Fatal("busy request was queued")
	}
	for _, tt := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/actuator/health", http.StatusOK},
		{http.MethodGet, "/HideBot/discord/version", http.StatusOK},
		{http.MethodGet, "/HideBot/discord?limit=-1", http.StatusBadRequest},
		{http.MethodPost, "/HideBot/discord", http.StatusBadRequest},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status {
			t.Fatalf("%s %s returned %d under load", tt.method, tt.path, rec.Code)
		}
	}
	for range 4 {
		store.release <- struct{}{}
		if rec := <-done; rec.Code != http.StatusOK {
			t.Fatalf("admitted request returned %d", rec.Code)
		}
	}
	if active := handler.historyStreams.Load(); active != 0 {
		t.Fatalf("capacity not released: %d active streams", active)
	}
}

func TestHistoryCapacityReleasedAfterError(t *testing.T) {
	store := &historyStore{err: errors.New("database unavailable")}
	handler := newHistoryHandler(store)
	for range 5 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected database error, got %d", rec.Code)
		}
	}
}

func TestHistoryStreamsValidJSONArray(t *testing.T) {
	handler := newHistoryHandler(&historyStore{rows: []model.StoreData{
		{SerialNumber: 1},
		{SerialNumber: 2},
		{SerialNumber: 3},
	}})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var rows []model.StoreData
	if err := json.NewDecoder(rec.Body).Decode(&rows); err != nil {
		t.Fatalf("response is not a JSON array: %v\n%s", err, rec.Body.String())
	}
	if len(rows) != 3 || rows[0].SerialNumber != 1 || rows[2].SerialNumber != 3 {
		t.Fatalf("unexpected rows %+v", rows)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord?limit=2", nil))
	rows = nil
	if err := json.NewDecoder(rec.Body).Decode(&rows); err != nil {
		t.Fatalf("limited response is not a JSON array: %v", err)
	}
	if len(rows) != 2 || rows[0].SerialNumber != 2 {
		t.Fatalf("expected the two most recent rows, got %+v", rows)
	}
}

func TestHistoryEmptyAndErrorCases(t *testing.T) {
	rec := httptest.NewRecorder()
	newHistoryHandler(&historyStore{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("expected empty array, got %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	newHistoryHandler(&historyStore{err: errors.New("boom")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 when the cursor fails before any row, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatal("history query exposed the underlying error")
	}

	rec = httptest.NewRecorder()
	newHistoryHandler(&historyStore{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord?limit=-1", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative limit, got %d", rec.Code)
	}
}

func TestHistoryRedactsLegacyPrivateFields(t *testing.T) {
	raw, err := bson.Marshal(bson.M{
		"posterIp":     "private_ip",
		"responseCode": "private_response",
		"discordMessage": bson.M{
			"url":    "https://example.org/webhooks/private_url",
			"extras": bson.M{"ip": "private_ip", "unknown": "private_extra", "color": "0"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var legacy model.StoreData
	if err := bson.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{HostURL: "https://public.example.org/"}
	store := &historyStore{rows: []model.StoreData{legacy}}
	handler := &Handler{service: service.NewDiscordService(cfg, store)}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/HideBot/discord", nil))
	body := rec.Body.String()
	if strings.Contains(body, "private_") || strings.Contains(body, "posterIp") ||
		!strings.Contains(body, cfg.HostURL) || !strings.Contains(body, `"color":"0"`) {
		t.Fatalf("unexpected history %s", body)
	}
	if legacy.DiscordMessage.Extras["ip"] != "private_ip" {
		t.Fatal("redaction mutated the stored row")
	}
}

func TestPostRejectsTrailingData(t *testing.T) {
	const valid = `{"username":"user","content":"hello","color":"#000000"}`
	for _, tt := range []struct {
		trailing string
		status   int
	}{
		{"{}", http.StatusBadRequest},
		{"not JSON", http.StatusBadRequest},
		{strings.Repeat(" ", maxPostBodyBytes), http.StatusRequestEntityTooLarge},
	} {
		rec := httptest.NewRecorder()
		newHistoryHandler(&historyStore{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/HideBot/discord", strings.NewReader(valid+tt.trailing)))
		if rec.Code != tt.status {
			t.Fatalf("expected %d, got %d", tt.status, rec.Code)
		}
	}
}

func TestPostRejectsOversizedBody(t *testing.T) {
	handler := newHistoryHandler(&historyStore{})
	body := strings.NewReader(`{"username":"a","content":"` + strings.Repeat("x", maxPostBodyBytes+1) + `"}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/HideBot/discord", body))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}
}

func TestAnonymousPostContract(t *testing.T) {
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/limited":
			w.Header().Set("Retry-After", "2.1")
			w.WriteHeader(http.StatusTooManyRequests)
		case "/bad-header":
			w.Header().Set("Retry-After", "private_token")
			w.WriteHeader(http.StatusTooManyRequests)
		case "/redirect":
			http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
		case "/delivered":
			body, err := io.ReadAll(r.Body)
			if err != nil || !bytes.Contains(body, []byte(`"color":0`)) ||
				bytes.Contains(body, []byte("private_")) || bytes.Contains(body, []byte(`"image"`)) ||
				bytes.Contains(body, []byte(`"thumbnail"`)) {
				t.Errorf("unexpected webhook: %s, %v", body, err)
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Error("unexpected dispatch")
		}
	}))
	defer webhook.Close()

	const valid = `{"username":" user ","content":"hello","color":"#000000","ip":"private_ip"}`
	for _, tt := range []struct {
		name       string
		body       string
		status     int
		code       string
		retryAfter string
	}{
		{"invalid", "{}", 400, "invalid_post", ""},
		{"unknown", `{"username":"u","content":"x","color":"fff000","targetId":"private_target"}`, 400, "unknown_target", ""},
		{"reserve", valid, 503, "store_unavailable", ""},
		{"network", valid, 502, "delivery_unconfirmed", ""},
		{"redirect", valid, 502, "delivery_unconfirmed", ""},
		{"limited", valid, 429, "rate_limited", "3"},
		{"bad-header", valid, 429, "rate_limited", ""},
		{"delivered", valid, 200, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{DiscordWebhook: webhook.URL + "/" + tt.name}
			store := &historyStore{}
			if tt.name == "network" {
				cfg.DiscordWebhook = "invalid://example.org/private_token"
			}
			if tt.name == "reserve" {
				store.err = errors.New("private_database")
			}
			handler := &Handler{service: service.NewDiscordService(cfg, store)}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/HideBot/discord", strings.NewReader(tt.body)))
			var response map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || rec.Code != tt.status ||
				rec.Header().Get("Retry-After") != tt.retryAfter || strings.Contains(rec.Body.String(), "private_") {
				t.Fatalf("unexpected result %d, %v, %s", rec.Code, rec.Header(), rec.Body)
			}
			if tt.status == 200 {
				if response["serialNumber"] != float64(42) || response["historySaved"] != true || response["username"] != "user" {
					t.Fatalf("incorrect receipt: %s", rec.Body)
				}
			} else if response["code"] != tt.code || response["error"] == nil {
				t.Fatalf("incorrect failure: %s", rec.Body)
			}
		})
	}
}
