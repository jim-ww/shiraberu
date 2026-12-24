package providers

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestInstancePoolTry(t *testing.T) {
	fetches := 0
	pool := &instancePool{fetch: func(context.Context) ([]string, error) {
		fetches++
		return []string{"a", "b", "c"}, nil
	}}

	var tried []string
	results, err := pool.try(context.Background(), func(_ context.Context, instance string) ([]SearchResult, error) {
		tried = append(tried, instance)
		if instance == "a" {
			return nil, errors.New("down")
		}
		return []SearchResult{{URL: instance}}, nil
	})
	if err != nil || len(results) != 1 || results[0].URL != "b" {
		t.Fatalf("got %v, %v; want result from b", results, err)
	}
	if !slices.Equal(tried, []string{"a", "b"}) {
		t.Fatalf("tried %v, want [a b]", tried)
	}

	list, _ := pool.list(context.Background())
	if !slices.Equal(list, []string{"b", "c", "a"}) {
		t.Fatalf("got %v, want failing instance demoted", list)
	}
	if fetches != 1 {
		t.Fatalf("instance list fetched %d times, want 1 (cached)", fetches)
	}
}

func TestParseInvidiousInstances(t *testing.T) {
	body := []byte(`[
		["a",{"type":"https","uri":"https://a.example/","api":true,"monitor":{"down":false}}],
		["b",{"type":"https","uri":"https://b.example","api":false}],
		["c",{"type":"onion","uri":"http://c.onion","api":true}],
		["d",{"type":"https","uri":"https://d.example","api":true,"monitor":{"down":true}}],
		["e",{"type":"https","uri":"https://e.example","api":true,"monitor":null}]
	]`)
	got, err := parseInvidiousInstances(body)
	if err != nil || !slices.Equal(got, []string{"https://a.example", "https://e.example"}) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestParsePipedInstances(t *testing.T) {
	body := []byte("Instance Name | Instance API URL | Location\n--- | --- | ---\nkavin.rocks (Official) | https://pipedapi.kavin.rocks | US\nducks.party | https://pipedapi.ducks.party/ | NL\n")
	got := parsePipedInstances(body)
	if !slices.Equal(got, []string{"https://pipedapi.kavin.rocks", "https://pipedapi.ducks.party"}) {
		t.Fatalf("got %v", got)
	}
}

func TestInvidiousParseResponse(t *testing.T) {
	body := []byte(`[{"type":"channel"},{"type":"video","title":"Cats","videoId":"AbC","author":"Dramecs","description":"d","lengthSeconds":941,"published":1795376866,
		"videoThumbnails":[{"quality":"maxres","url":"/vi/AbC/maxres.jpg"},{"quality":"medium","url":"/vi/AbC/mqdefault.jpg"}]}]`)
	results, err := NewInvidious(nil).parseResponse(body, "https://inv.example", 1)
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cats",
		URL:         "https://www.youtube.com/watch?v=AbC",
		Description: "d",
		Thumbnail:   "https://inv.example/vi/AbC/mqdefault.jpg",
		Duration:    "15:41",
		Author:      "Dramecs",
		Published:   time.Unix(1795376866, 0).UTC(),
		Page:        1,
		Provider:    "invidious",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}
}

func TestPipedParseResponse(t *testing.T) {
	body := []byte(`{"items":[{"url":"/channel/x","type":"channel"},{"url":"/watch?v=AbC","type":"stream","title":"Cats","thumbnail":"https://proxy.example/vi/AbC.jpg",
		"uploaderName":"Dramecs","shortDescription":"d","duration":947,"uploaded":1796330336612}]}`)
	results, err := NewPiped(nil).parseResponse(body, "https://piped.example")
	if err != nil {
		t.Fatal(err)
	}
	want := SearchResult{
		Title:       "Cats",
		URL:         "https://www.youtube.com/watch?v=AbC",
		Description: "d",
		Thumbnail:   "https://proxy.example/vi/AbC.jpg",
		Duration:    "15:47",
		Author:      "Dramecs",
		Published:   time.UnixMilli(1796330336612).UTC(),
		Provider:    "piped",
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0], want) {
		t.Fatalf("got %+v\nwant %+v", results, want)
	}

	if _, err := NewPiped(nil).parseResponse([]byte(`{"error":"x"}`), "https://piped.example"); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("got err %v, want ErrMalformedResponse", err)
	}
}
