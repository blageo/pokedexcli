package pokeapi

import (
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(time.Minute)
	key := "https://pokeapi.co/api/v2/location-area/"
	val := []byte(`{"count":1}`)

	cache.Add(key, val)
	got, ok := cache.Get(key)
	if !ok {
		t.Fatal("expected cache hit, got miss")
	}
	if string(got) != string(val) {
		t.Errorf("expected %s, got %s", val, got)
	}
}

func TestCacheMiss(t *testing.T) {
	cache := NewCache(time.Minute)
	_, ok := cache.Get("https://pokeapi.co/api/v2/location-area/")
	if ok {
		t.Fatal("expected cache miss, got hit")
	}
}

func TestCacheReap(t *testing.T) {
	interval := 10 * time.Millisecond
	cache := NewCache(interval)
	key := "https://pokeapi.co/api/v2/location-area/"
	cache.Add(key, []byte(`{"count":1}`))

	time.Sleep(interval * 3)

	_, ok := cache.Get(key)
	if ok {
		t.Fatal("expected entry to be reaped, but it was still present")
	}
}
