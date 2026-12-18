// Package render turns loaded content into a static site directory.
package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/science-of-ai-eval/science-of-ai-eval.github.io/internal/content"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

type Options struct {
	ContentDir  string
	TemplateDir string
	StaticDir   string
	OutDir      string
	Now         time.Time
	Dev         bool   // injects the live-reload snippet used by `serve`
	BuildID     string // changes on every build; polled by live reload
}

// Page is the root value handed to templates.
type Page struct {
	*content.Content
	Now      time.Time
	Year     int
	Next     *content.ImportantDate // next upcoming date, for the hero countdown
	Dev      bool
	BuildID  string
	BasePath string
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Typographer),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

// Build renders the whole site into opts.OutDir.
func Build(opts Options) error {
	c, err := content.Load(opts.ContentDir)
	if err != nil {
		return err
	}
	if err := safeToClean(opts.OutDir); err != nil {
		return err
	}
	if err := os.RemoveAll(opts.OutDir); err != nil {
		return err
	}
	if err := copyDir(opts.StaticDir, opts.OutDir); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	page := &Page{
		Content: c,
		Now:     opts.Now,
		Year:    opts.Now.Year(),
		Dev:     opts.Dev,
		BuildID: opts.BuildID,
	}
	for i := range c.Dates {
		if d := &c.Dates[i]; d.Known() && d.At.After(opts.Now) {
			page.Next = d
			break
		}
	}

	t, err := parseTemplates(opts)
	if err != nil {
		return err
	}
	for name, file := range map[string]string{
		"index": "index.html",
		"404":   "404.html",
	} {
		page.BasePath = ""
		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, name, page); err != nil {
			return fmt.Errorf("render %s: %w", file, err)
		}
		outPath := filepath.Join(opts.OutDir, file)
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func parseTemplates(opts Options) (*template.Template, error) {
	t := template.New("")
	t.Funcs(template.FuncMap{
		"md":       renderMarkdown,
		"mdInline": renderMarkdownInline,
		"fmtDate":  func(t time.Time) string { return t.Format("Mon, Jan 2, 2006") },
		"longDate": func(t time.Time) string { return t.Format("Monday, January 2, 2006") },
		"shortDate": func(t time.Time) string {
			return t.Format("Jan 2")
		},
		"isoTime":  func(t time.Time) string { return t.Format(time.RFC3339) },
		"isPast":   func(t time.Time) bool { return !t.IsZero() && t.Before(opts.Now) },
		"initials": initials,
		"slug":     slug,
		"join":     strings.Join,
		"lower":    strings.ToLower,
		"splitParagraphs": func(s string) []string {
			s = strings.ReplaceAll(s, "\r\n", "\n")
			parts := strings.Split(s, "\n\n")
			var paragraphs []string
			for _, part := range parts {
				if part = strings.TrimSpace(part); part != "" {
					paragraphs = append(paragraphs, part)
				}
			}
			return paragraphs
		},
		// emailBreak escapes an address and lets it wrap only after the "@".
		"emailBreak": func(addr string) template.HTML {
			return template.HTML(strings.Replace(template.HTMLEscapeString(addr), "@", "@<wbr>", 1))
		},
		"asset": assetHasher(opts.StaticDir),
		// section renders the template named "section-<id>" so the order of
		// sections on the page is driven by site.yaml.
		"section": func(id string, data any) (template.HTML, error) {
			var buf bytes.Buffer
			if err := t.ExecuteTemplate(&buf, "section-"+id, data); err != nil {
				return "", fmt.Errorf("site.yaml sections: %q: %w", id, err)
			}
			return template.HTML(buf.String()), nil
		},
	})
	for _, pattern := range []string{"*.html", "sections/*.html"} {
		files, err := filepath.Glob(filepath.Join(opts.TemplateDir, pattern))
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			continue
		}
		if _, err := t.ParseFiles(files...); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func renderMarkdown(s string) (template.HTML, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(s), &buf); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

// renderMarkdownInline renders a one-paragraph snippet without the <p> wrapper.
func renderMarkdownInline(s string) (template.HTML, error) {
	h, err := renderMarkdown(s)
	if err != nil {
		return "", err
	}
	out := strings.TrimSpace(string(h))
	if strings.HasPrefix(out, "<p>") && strings.HasSuffix(out, "</p>") && strings.Count(out, "<p>") == 1 {
		out = out[3 : len(out)-4]
	}
	return template.HTML(out), nil
}

func initials(name string) string {
	var b strings.Builder
	for _, w := range strings.Fields(name) {
		r := []rune(w)
		if len(r) > 0 && unicode.IsLetter(r[0]) {
			b.WriteRune(unicode.ToUpper(r[0]))
		}
	}
	s := []rune(b.String())
	if len(s) > 2 {
		s = []rune{s[0], s[len(s)-1]}
	}
	return string(s)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// assetHasher returns a func that appends a content hash to a static asset
// path so browsers and CDNs pick up changes immediately.
func assetHasher(staticDir string) func(string) (string, error) {
	cache := map[string]string{}
	return func(p string) (string, error) {
		if v, ok := cache[p]; ok {
			return v, nil
		}
		b, err := os.ReadFile(filepath.Join(staticDir, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("asset %q: %w", p, err)
		}
		sum := sha256.Sum256(b)
		v := p + "?v=" + hex.EncodeToString(sum[:])[:10]
		cache[p] = v
		return v, nil
	}
}

func safeToClean(out string) error {
	abs, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	wd, _ := os.Getwd()
	if out == "" || abs == "/" || abs == wd {
		return fmt.Errorf("refusing to use %q as the output directory", out)
	}
	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}
