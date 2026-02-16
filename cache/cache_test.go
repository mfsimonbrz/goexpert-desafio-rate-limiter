package cache

import (
	"testing"
	"time"
)

func TestAddCacheItem(t *testing.T) {
	client := NewRedisCache("localhost", "6379", "", 2)
	client.Clear()
	expiryInterval := 1 * time.Minute
	expect := true
	got, err := client.AddCacheItem("abc123", 5, expiryInterval)

	if got != expect {
		t.Errorf("expeted %t, got %t", expect, got)
	}

	if err != nil {
		t.Errorf("error should be nil, got %s", err.Error())
	}

	expect = false
	for range 5 {
		got, err = client.AddCacheItem("abc123", 5, expiryInterval)
	}

	if got != expect {
		t.Errorf("expeted %t, got %t", expect, got)
	}
}
func TestLoadApiKeyLimits(t *testing.T) {
	cache := NewRedisCache("localhost", "6379", "", 2)
	cache.Clear()
	source := "abc123:2,qup:5,lpi:6"
	expect := 2
	cache.LoadApiKeyLimits(source)
	got := cache.GetApiKeyLimit("abc123")

	if got != expect {
		t.Errorf("got %d, expected %d", got, expect)
	}

	expect = 6
	got = cache.GetApiKeyLimit("lpi")

	if got != expect {
		t.Errorf("got %d, expected %d", got, expect)
	}
}
