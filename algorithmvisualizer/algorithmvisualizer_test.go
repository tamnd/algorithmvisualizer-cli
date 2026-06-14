package algorithmvisualizer_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/algorithmvisualizer-cli/algorithmvisualizer"
)

const testTreeJSON = `{
  "tree": [
    {"path": ".images", "type": "tree"},
    {"path": "Backtracking", "type": "tree"},
    {"path": "Backtracking/Knight's Tour Problem", "type": "tree"},
    {"path": "Backtracking/N-Queens Problem", "type": "tree"},
    {"path": "Dynamic Programming", "type": "tree"},
    {"path": "Dynamic Programming/Fibonacci Sequence", "type": "tree"},
    {"path": "Dynamic Programming/Knapsack Problem", "type": "tree"},
    {"path": "Backtracking/Knight's Tour Problem/code.js", "type": "blob"},
    {"path": "Backtracking/N-Queens Problem/code.js", "type": "blob"}
  ]
}`

func newTestServer(t *testing.T) (*httptest.Server, algorithmvisualizer.Config) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testTreeJSON))
	}))
	t.Cleanup(srv.Close)

	cfg := algorithmvisualizer.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return srv, cfg
}

func TestList(t *testing.T) {
	_, cfg := newTestServer(t)
	client := algorithmvisualizer.NewClient(cfg)

	algos, err := client.List(context.Background(), "", 0)
	if err != nil {
		t.Fatal(err)
	}
	// .images (dot-prefix) skipped, depth-1 dirs skipped, blobs skipped
	// Expect: Knight's Tour, N-Queens, Fibonacci, Knapsack = 4
	if len(algos) != 4 {
		t.Errorf("List() = %d algorithms, want 4", len(algos))
		for _, a := range algos {
			t.Logf("  %+v", a)
		}
	}
}

func TestListCategory(t *testing.T) {
	_, cfg := newTestServer(t)
	client := algorithmvisualizer.NewClient(cfg)

	algos, err := client.List(context.Background(), "Backtracking", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(algos) != 2 {
		t.Errorf("List(Backtracking) = %d, want 2", len(algos))
	}
	for _, a := range algos {
		if a.Category != "Backtracking" {
			t.Errorf("unexpected category %q", a.Category)
		}
	}
}

func TestSearch(t *testing.T) {
	_, cfg := newTestServer(t)
	client := algorithmvisualizer.NewClient(cfg)

	algos, err := client.Search(context.Background(), "queen", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(algos) != 1 {
		t.Errorf("Search(queen) = %d, want 1", len(algos))
	}
	if len(algos) > 0 && algos[0].Name != "N-Queens Problem" {
		t.Errorf("got name %q, want %q", algos[0].Name, "N-Queens Problem")
	}
}

func TestCategories(t *testing.T) {
	_, cfg := newTestServer(t)
	client := algorithmvisualizer.NewClient(cfg)

	cats, err := client.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 {
		t.Errorf("Categories() = %d, want 2", len(cats))
	}

	want := map[string]int{
		"Backtracking":       2,
		"Dynamic Programming": 2,
	}
	for _, c := range cats {
		if got, ok := want[c.Name]; !ok {
			t.Errorf("unexpected category %q", c.Name)
		} else if got != c.Count {
			t.Errorf("category %q count = %d, want %d", c.Name, c.Count, got)
		}
	}
}

func TestAlgorithmJSON(t *testing.T) {
	a := algorithmvisualizer.Algorithm{
		Rank:     1,
		Category: "Backtracking",
		Name:     "N-Queens Problem",
		URL:      "https://github.com/algorithm-visualizer/algorithms/tree/master/Backtracking/N-Queens Problem",
	}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var got algorithmvisualizer.Algorithm
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Rank != a.Rank || got.Name != a.Name || got.Category != a.Category {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}
