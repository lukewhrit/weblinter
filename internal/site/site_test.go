package site

import (
	"testing"
	"testing/fstest"
)

func TestLoadFSResolvesAssets(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html": {Data: []byte(`<html><head>
			<link rel="stylesheet" href="/css/site.css?v=3">
			<script src="https://cdn.example.com/lib.js"></script>
		</head><body><img src="img/logo.png"><img src="missing.png"></body></html>`)},
		"blog/post/index.html": {Data: []byte(`<link rel="Preload Stylesheet" href="../../css/site.css"><img src="../../../escape.png">`)},
		"css/site.css":         {Data: []byte("body{}")},
		"img/logo.png":         {Data: make([]byte, 100)},
		"node_modules/x.html":  {Data: []byte("<p>skip</p>")},
		".cache/y.html":        {Data: []byte("<p>skip</p>")},
	}

	s, err := LoadFS(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(s.Pages); got != 2 {
		t.Fatalf("got %d pages, want 2 (node_modules and dot dirs skipped)", got)
	}

	// Pages are sorted: blog/post/index.html, index.html.
	post, index := s.Pages[0], s.Pages[1]

	want := []Asset{
		{Kind: KindStylesheet, Ref: "/css/site.css?v=3", Path: "css/site.css", Size: 6},
		{Kind: KindScript, Ref: "https://cdn.example.com/lib.js", External: true},
		{Kind: KindImage, Ref: "img/logo.png", Path: "img/logo.png", Size: 100},
		{Kind: KindImage, Ref: "missing.png", Missing: true},
	}
	if len(index.Assets) != len(want) {
		t.Fatalf("index assets = %+v", index.Assets)
	}
	for i, a := range index.Assets {
		if a != want[i] {
			t.Errorf("asset %d = %+v, want %+v", i, a, want[i])
		}
	}

	if len(post.Assets) != 2 {
		t.Fatalf("post assets = %+v", post.Assets)
	}
	if post.Assets[0].Path != "css/site.css" {
		t.Errorf("relative ref resolved to %q", post.Assets[0].Path)
	}
	if !post.Assets[1].Missing {
		t.Errorf("ref escaping the root should be missing, got %+v", post.Assets[1])
	}
}

func TestLoadFSNoHTML(t *testing.T) {
	if _, err := LoadFS(fstest.MapFS{"a.css": {Data: []byte("x")}}); err == nil {
		t.Fatal("want error for a directory with no HTML")
	}
}
