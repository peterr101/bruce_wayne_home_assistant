package market

import (
	"ai-home-assist/internal/components/httpclient"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func bestSector(t *testing.T, quotes map[string]string, fallback string) (*Sector, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Finnhub-Token") != "key" {
			t.Error("the API key wasn't sent")
		}
		quote, found := quotes[r.URL.Query().Get("symbol")]
		if !found {
			quote = fallback
		}
		_, _ = fmt.Fprint(w, quote)
	}))
	defer server.Close()
	client := Client{HTTP: httpclient.New(time.Millisecond), BaseURL: server.URL, APIKey: "key"}
	return client.BestSector(t.Context())
}

func TestBestSectorPicksTheHighestChange(t *testing.T) {
	best, err := bestSector(t, map[string]string{"XLE": `{"c":90,"dp":-0.2,"t":1767214800}`}, `{"c":50,"dp":-1.5,"t":1767214800}`)
	if err != nil {
		t.Fatal(err)
	}
	if best.Name != "energy" || best.PercentChange != -0.2 {
		t.Fatalf("got %+v", best)
	}
}

func TestBestSectorFailsWhenASectorIsMissing(t *testing.T) {
	if best, err := bestSector(t, map[string]string{"XLK": `{"c":0,"dp":null,"t":0}`}, `{"c":50,"dp":1,"t":1767214800}`); err == nil {
		t.Fatalf("expected an error, got %+v", best)
	}
}
