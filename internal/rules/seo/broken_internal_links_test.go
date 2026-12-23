package seo

import (
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func page(html string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(html)} }

func TestBrokenInternalLinks(t *testing.T) {
	site := func(index string) fstest.MapFS {
		return fstest.MapFS{
			"index.html":          page(index),
			"about.html":          page(`<h1 id="team">Team</h1>`),
			"blog/index.html":     page(`<a href="../about">About</a> <a href="post">Post</a> <a href="../../../about.html">Clamped</a>`),
			"blog/post.html":      page(`<a href="/">Home</a> <a href="./">Blog</a>`),
			"docs/guide/a.htm":    page(`<a name="legacy">x</a>`),
			"files/report v2.pdf": {Data: []byte("%PDF")},
		}
	}

	valid := []string{
		`<a href="/about">clean URL</a>`,
		`<a href="/about.html">file</a>`,
		`<a href="blog/">dir</a>`,
		`<a href="/blog/post">clean URL in a dir</a>`,
		`<a href="/blog/post.html?ref=nav#top">query and fragment</a>`,
		`<a href="/files/report%20v2.pdf">encoded</a>`,
		`<a href="/docs/guide/a">htm page</a>`,
		`<a href="https://example.com/missing">external</a> <a href="//cdn.example.com/x">protocol-relative</a>`,
		`<a href="mailto:a@example.com">mail</a> <a href="tel:123">tel</a> <a href="javascript:void(0)">js</a>`,
		`<a href="#nowhere">fragments are off by default</a> <a href="">empty</a> <a>no href</a>`,
		`<map><area href="/about" alt="About"></map>`,
		`<base href="https://example.com/app/"><a href="relative-to-external-base">skipped</a>`,
		`<base href="/blog/"><a href="post">resolved against base</a>`,
		`<template><a href="/missing">inert</a></template>`,
	}
	for i, html := range valid {
		if got := linttest.Run(t, brokenInternalLinks{}, site(html), nil); len(got) != 0 {
			t.Errorf("valid[%d] %s: got %+v", i, html, got)
		}
	}

	invalid := []struct {
		html string
		want int
	}{
		{`<a href="/missing">x</a>`, 1},
		{`<a href="/missing">x</a> <a href="/missing">same href reported once</a>`, 1},
		{`<a href="/About">case matters on most hosts</a>`, 1},
		{`<a href="/about/">about.html is not a directory</a>`, 1},
		{`<a href="/blog/nope.html">x</a> <area href="gone" alt="">`, 2},
		{`<a href="/files/report v3.pdf">x</a>`, 1},
	}
	for i, tc := range invalid {
		got := linttest.Run(t, brokenInternalLinks{}, site(tc.html), nil)
		if len(got) != tc.want {
			t.Errorf("invalid[%d] %s: want %d diagnostics, got %+v", i, tc.html, tc.want, got)
		}
		for _, d := range got {
			if d.File != "index.html" || d.Location == "" {
				t.Errorf("invalid[%d]: unexpected diagnostic %+v", i, d)
			}
		}
	}

	t.Run("checkFragments", func(t *testing.T) {
		opts := map[string]any{"checkfragments": true}
		ok := `<h2 id="intro">Intro</h2><a href="#intro">a</a> <a href="#top">b</a> <a href="/about#team">c</a> <a href="/docs/guide/a.htm#legacy">d</a> <a href="/files/report%20v2.pdf#page=2">pdf</a>`
		if got := linttest.Run(t, brokenInternalLinks{}, site(ok), opts); len(got) != 0 {
			t.Errorf("got %+v", got)
		}
		bad := `<a href="#intro">a</a> <a href="/about#founders">b</a>`
		if got := linttest.Run(t, brokenInternalLinks{}, site(bad), opts); len(got) != 2 {
			t.Errorf("want 2 diagnostics, got %+v", got)
		}
	})

	t.Run("basePath", func(t *testing.T) {
		opts := map[string]any{"basepath": "/docs/"}
		ok := `<a href="/docs/about">a</a> <a href="/docs">root</a> <a href="/other-app/">outside base</a> <a href="about">relative</a>`
		if got := linttest.Run(t, brokenInternalLinks{}, site(ok), opts); len(got) != 0 {
			t.Errorf("got %+v", got)
		}
		if got := linttest.Run(t, brokenInternalLinks{}, site(`<a href="/docs/missing">x</a>`), opts); len(got) != 1 {
			t.Errorf("want 1 diagnostic, got %+v", got)
		}
	})

	t.Run("invalid option", func(t *testing.T) {
		if err := linttest.RunErr(t, brokenInternalLinks{}, site(""), map[string]any{"basePath": 3.0}); err == nil {
			t.Error("want an error for a non-string basePath")
		}
	})
}
