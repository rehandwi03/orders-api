package store

import "testing"

func TestListReturnsSeedData(t *testing.T) {
	t.Parallel()

	orders := New().List()
	if len(orders) != 2 {
		t.Fatalf("got %d orders, want 2", len(orders))
	}
}

func TestCreateAddsOrder(t *testing.T) {
	t.Parallel()

	s := New()
	order := s.Create("monitor", 3)
	if order.ID != "ord-3" {
		t.Fatalf("got id %q, want ord-3", order.ID)
	}
	if got := len(s.List()); got != 3 {
		t.Fatalf("got %d orders after create, want 3", got)
	}
}

func TestListReturnsCopy(t *testing.T) {
	t.Parallel()

	s := New()
	orders := s.List()
	orders[0].Item = "changed"
	if s.List()[0].Item == "changed" {
		t.Fatal("mutating the returned slice changed store state")
	}
}
