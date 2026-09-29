package main

import (
	"strings"
	"testing"
)

func TestIsDraftPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"_drafts/post.md", true},
		{"content/_drafts/hello.md", true},
		{"posts/drafts/hello.markdown", true},
		{"posts/.drafts/hello.mdx", true},
		{"posts/my-post.draft.md", true},
		{"posts/my-post_draft.md", true},
		{"posts/draft.md", true},
		{"posts/2026-09-16-hello.md", false},
		{"posts/nfl-draft-2026.md", false},
		{"posts/drafting-an-essay.md", false},
		{"my-drafts.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := isDraftPath(tt.path)
			if got != tt.want {
				t.Errorf("isDraftPath(%q) = %v; want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestIsDraftContentYAML(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name: "draft true boolean",
			content: `---
title: "Hello World"
draft: true
---
Body content`,
			want: true,
		},
		{
			name: "draft false boolean",
			content: `---
title: "Hello World"
draft: false
---
Body content`,
			want: false,
		},
		{
			name: "draft true string",
			content: `---
title: "Hello World"
draft: "true"
---
Body content`,
			want: true,
		},
		{
			name: "draft yes",
			content: `---
title: "Hello World"
draft: yes
---
Body content`,
			want: true,
		},
		{
			name: "draft 1 integer",
			content: `---
title: "Hello World"
draft: 1
---
Body content`,
			want: true,
		},
		{
			name: "published false",
			content: `---
title: "Hello World"
published: false
---
Body content`,
			want: true,
		},
		{
			name: "published true",
			content: `---
title: "Hello World"
published: true
---
Body content`,
			want: false,
		},
		{
			name: "no draft field",
			content: `---
title: "Hello World"
date: 2026-09-16
---
Body content`,
			want: false,
		},
		{
			name: "title contains draft word",
			content: `---
title: "How to draft a blog post"
tags:
  - draft
---
Body content with draft mentions`,
			want: false,
		},
		{
			name: "closing delimiter dots",
			content: `---
title: "Hello World"
draft: true
...
Body content`,
			want: true,
		},
		{
			name:    "UTF-8 BOM with draft",
			content: "\ufeff---\ntitle: \"Hello\"\ndraft: true\n---\nBody",
			want:    true,
		},
		{
			name: "unquoted colon in title fallback",
			content: `---
title: Note: Something
draft: true
---
Body`,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDraftContent(tt.content)
			if got != tt.want {
				t.Errorf("isDraftContent() = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestIsDraftContentTOML(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name: "toml draft true",
			content: `+++
title = "Hello"
draft = true
+++
Body`,
			want: true,
		},
		{
			name: "toml draft false",
			content: `+++
title = "Hello"
draft = false
+++
Body`,
			want: false,
		},
		{
			name: "toml published false",
			content: `+++
title = "Hello"
published = false
+++
Body`,
			want: true,
		},
		{
			name: "toml no draft field",
			content: `+++
title = "Draft essay"
+++
Body`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDraftContent(tt.content)
			if got != tt.want {
				t.Errorf("isDraftContent() = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestIsDraftContentJSON(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "json draft true",
			content: `{"title": "Hello", "draft": true}`,
			want:    true,
		},
		{
			name:    "json draft false",
			content: `{"title": "Hello", "draft": false}`,
			want:    false,
		},
		{
			name:    "json published false",
			content: `{"title": "Hello", "published": false}`,
			want:    true,
		},
		{
			name:    "json without draft",
			content: `{"title": "Draft post"}`,
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDraftContent(tt.content)
			if got != tt.want {
				t.Errorf("isDraftContent() = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestIsDraftContentNoFrontmatter(t *testing.T) {
	content := "# My First Post\n\nThis article talks about the draft."
	if isDraftContent(content) {
		t.Errorf("expected isDraftContent to return false for markdown without frontmatter")
	}
}

func TestIsDraftPost(t *testing.T) {
	// Draft by path even if content has no frontmatter
	if !isDraftPost("_drafts/my-post.md", "# Hello") {
		t.Errorf("expected isDraftPost to be true for draft path")
	}

	// Draft by frontmatter even if path looks published
	if !isDraftPost("posts/hello.md", "---\ndraft: true\n---\nContent") {
		t.Errorf("expected isDraftPost to be true for draft frontmatter")
	}

	// Non-draft post
	if isDraftPost("posts/hello.md", "---\ndraft: false\n---\nContent") {
		t.Errorf("expected isDraftPost to be false for non-draft post")
	}
}

func TestFilterPostFilesExcludesDraftPaths(t *testing.T) {
	files := []string{
		"_drafts/draft1.md",
		"posts/drafts/draft2.md",
		"posts/hello.draft.md",
		"posts/hello.md",
		"posts/world.markdown",
		"README.md",
	}

	got := filterPostFiles(files, "")
	expected := []string{"posts/hello.md", "posts/world.markdown", "README.md"}
	if len(got) != len(expected) {
		t.Fatalf("expected %d files, got %d: %v", len(expected), len(got), got)
	}
	for i, f := range expected {
		if got[i] != f {
			t.Errorf("expected got[%d] == %s, got %s", i, f, got[i])
		}
	}
}

func TestBuildAnnouncementBody(t *testing.T) {
	commitSummary := "- Add first post (Alice)\n"
	posts := []postFile{
		{
			path:    "posts/hello.md",
			content: "---\ntitle: Hello\n---\n\nWelcome to my blog!\n```go\nfmt.Println(\"hi\")\n```",
		},
	}

	body := buildAnnouncementBody(commitSummary, posts)
	if !strings.Contains(body, commitSummary) {
		t.Errorf("expected body to contain commit summary")
	}
	if !strings.Contains(body, "**New Post:**\n- `posts/hello.md`") {
		t.Errorf("expected body to contain new post list")
	}
	if !strings.Contains(body, "posts/hello.md\n\n") {
		t.Errorf("expected body to contain post filename header")
	}
	if !strings.Contains(body, "` `` `go") {
		t.Errorf("expected triple backticks to be escaped")
	}
	if strings.Contains(body, "**Published Post:**") {
		t.Errorf("expected no published section when nothing was unpublished")
	}
}

func TestBuildAnnouncementBodySeparatesPublishedPosts(t *testing.T) {
	posts := []postFile{
		{path: "posts/fresh.md", content: "# fresh", kind: postKindNew},
		{path: "posts/hello.md", content: "---\ndraft: false\n---\n# hello", kind: postKindPublished},
		{path: "posts/other.md", content: "# other", kind: postKindPublished},
	}

	body := buildAnnouncementBody("- unpublish two\n", posts)

	wantNew := "**New Post:**\n- `posts/fresh.md`\n"
	if !strings.Contains(body, wantNew) {
		t.Errorf("expected new post section %q in body:\n%s", wantNew, body)
	}
	wantPublished := "**Published Post:**\n- `posts/hello.md`\n- `posts/other.md`\n"
	if !strings.Contains(body, wantPublished) {
		t.Errorf("expected published section %q in body:\n%s", wantPublished, body)
	}
}

func TestHasRemovedDraftPath(t *testing.T) {
	tests := []struct {
		name    string
		removed []string
		file    string
		want    bool
	}{
		{
			name:    "moved out of drafts directory",
			removed: []string{"_drafts/hello.md"},
			file:    "posts/hello.md",
			want:    true,
		},
		{
			name:    "renamed off draft filename",
			removed: []string{"posts/hello.draft.md"},
			file:    "posts/hello.md",
			want:    true,
		},
		{
			name:    "unrelated deletion",
			removed: []string{"posts/old-post.md"},
			file:    "posts/hello.md",
			want:    false,
		},
		{
			name:    "different base name",
			removed: []string{"_drafts/world.md"},
			file:    "posts/hello.md",
			want:    false,
		},
		{
			name:    "no removals",
			removed: nil,
			file:    "posts/hello.md",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasRemovedDraftPath(tt.removed, tt.file); got != tt.want {
				t.Errorf("hasRemovedDraftPath(%v, %q) = %v; want %v", tt.removed, tt.file, got, tt.want)
			}
		})
	}
}

func TestPushSummaryCollectsModifiedAndRemoved(t *testing.T) {
	payload := map[string]any{
		"commits": []any{
			map[string]any{
				"message":  "unpublish hello",
				"author":   map[string]any{"name": "Alice"},
				"added":    []any{"posts/new.md"},
				"removed":  []any{"_drafts/hello.md"},
				"modified": []any{"posts/hello.md"},
			},
		},
	}

	changes, err := pushSummary(payload)
	if err != nil {
		t.Fatalf("pushSummary() error = %v", err)
	}

	if changes.summary != "- unpublish hello (Alice)\n" {
		t.Errorf("summary = %q", changes.summary)
	}
	assertPaths(t, "added", changes.added, []string{"posts/new.md"})
	assertPaths(t, "removed", changes.removed, []string{"_drafts/hello.md"})
	assertPaths(t, "modified", changes.modified, []string{"posts/hello.md"})
}

func TestPushSummaryNoCommits(t *testing.T) {
	changes, err := pushSummary(map[string]any{})
	if err != nil {
		t.Fatalf("pushSummary() error = %v", err)
	}
	if changes.summary != "" || len(changes.added) != 0 || len(changes.modified) != 0 {
		t.Errorf("expected empty changes, got %+v", changes)
	}
}

func TestGetBaseSHA(t *testing.T) {
	tests := []struct {
		name    string
		payload map[string]any
		want    string
	}{
		{"normal push", map[string]any{"before": "abc123"}, "abc123"},
		{"branch creation", map[string]any{"before": "0000000000000000000000000000000000000000"}, ""},
		{"missing", map[string]any{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getBaseSHA(tt.payload); got != tt.want {
				t.Errorf("getBaseSHA() = %q; want %q", got, tt.want)
			}
		})
	}
}

func assertPaths(t *testing.T, field string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v; want %v", field, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s[%d] = %q; want %q", field, i, got[i], want[i])
		}
	}
}
