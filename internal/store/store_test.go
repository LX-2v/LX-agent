package store

import (
	"testing"

	"github.com/google/pprof/profile"
)

func TestByteBudgetEvictsLeastRecentlyUsed(t *testing.T) {
	s, err := New(10)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Put(&profile.Profile{}, 5)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Put(&profile.Profile{}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(a); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Put(&profile.Profile{}, 5); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(b); err != ErrNotFound {
		t.Fatalf("expected LRU eviction, got %v", err)
	}
	if _, err = s.Get(a); err != nil {
		t.Fatalf("recent item evicted: %v", err)
	}
}

func TestNewRejectsNonPositiveBudget(t *testing.T) {
	for _, budget := range []int64{0, -1} {
		if _, err := New(budget); err == nil {
			t.Fatalf("New(%d) expected error", budget)
		}
	}
}

func TestPutRejectsInvalidProfilesAndSizes(t *testing.T) {
	s, err := New(10)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		p    *profile.Profile
		size int64
	}{
		{name: "nil profile", size: 1},
		{name: "zero size", p: &profile.Profile{}, size: 0},
		{name: "negative size", p: &profile.Profile{}, size: -1},
		{name: "over budget", p: &profile.Profile{}, size: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.Put(tc.p, tc.size); err == nil {
				t.Fatalf("Put(%v, %d) expected error", tc.p, tc.size)
			}
		})
	}
}

func TestGetMissingID(t *testing.T) {
	s, err := New(10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("missing"); err != ErrNotFound {
		t.Fatalf("Get(missing) error = %v, want %v", err, ErrNotFound)
	}
}
