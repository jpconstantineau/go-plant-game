package plant_test

import (
	"github.com/jpconstantineau/go-plant-game/plant"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestVoice(t *testing.T) {
	s := plant.Library(t.TempDir())
	if s.Voice("https://example.com", "test") != "" {
		t.Fatal("external endpoint")
	}
	for _, word := range []string{"steady", "Ship 42 units", "unknown"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/chat/completions" {
				t.Error(r.URL)
			}
			w.Write([]byte(`{"choices":[{"message":{"content":"` + word + `"}}]}`))
		}))
		if result := s.Voice(server.URL+"/v1", "test"); (result != "") != (word == "steady") {
			t.Fatal(result)
		}
		server.Close()
	}
}
func TestTimeoutIsolation(t *testing.T) {
	s := market(t, "Mixed")
	other := market(t, "Mixed")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1700 * time.Millisecond)
		w.Write([]byte("late"))
	}))
	defer server.Close()
	done := make(chan string, 1)
	go func() { done <- s.Voice(server.URL+"/v1", "test") }()
	a := command(t, s, "Advance", 6000)
	b := command(t, other, "Advance", 6000)
	if a.Cash != b.Cash || !reflect.DeepEqual(a.Market, b.Market) || a.Report() != b.Report() || <-done != "" {
		t.Fatal("voice isolation")
	}
}
