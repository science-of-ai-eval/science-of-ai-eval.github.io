// Command site builds the workshop website into a static directory, or
// serves it locally with rebuild-on-change and live reload.
//
//	go run ./cmd/site build [-out public]
//	go run ./cmd/site serve [-addr :8080]
package main

import (
	"flag"
	"fmt"
	"html"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/science-of-ai-eval/science-of-ai-eval.github.io/internal/render"
)

func main() {
	cmd := "build"
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "build" || args[0] == "serve") {
		cmd, args = args[0], args[1:]
	}

	fl := flag.NewFlagSet(cmd, flag.ExitOnError)
	out := fl.String("out", "public", "output directory")
	contentDir := fl.String("content", "content", "content directory")
	templateDir := fl.String("templates", "templates", "templates directory")
	staticDir := fl.String("static", "static", "static assets directory")
	addr := fl.String("addr", "localhost:8080", "listen address (serve only)")
	fl.Parse(args)

	opts := render.Options{
		ContentDir:  *contentDir,
		TemplateDir: *templateDir,
		StaticDir:   *staticDir,
		OutDir:      *out,
	}

	switch cmd {
	case "build":
		opts.Now = time.Now()
		if err := render.Build(opts); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("built %s\n", *out)
	case "serve":
		serve(opts, *addr)
	}
}

func serve(opts render.Options, addr string) {
	opts.Dev = true
	var (
		mu       sync.RWMutex
		buildID  string
		buildErr error
	)
	build := func() {
		o := opts
		o.Now = time.Now()
		o.BuildID = strconv.FormatInt(o.Now.UnixNano(), 36)
		err := render.Build(o)
		mu.Lock()
		buildID, buildErr = o.BuildID, err
		mu.Unlock()
		if err != nil {
			log.Printf("build failed: %v", err)
		} else {
			log.Printf("rebuilt")
		}
	}
	build()

	go func() {
		last := fingerprint(opts.ContentDir, opts.TemplateDir, opts.StaticDir)
		for range time.Tick(400 * time.Millisecond) {
			if fp := fingerprint(opts.ContentDir, opts.TemplateDir, opts.StaticDir); fp != last {
				last = fp
				build()
			}
		}
	}()

	files := http.FileServer(http.Dir(opts.OutDir))
	http.HandleFunc("/__build", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Cache-Control", "no-store")
		// The live-reload snippet only acts on responses carrying this header,
		// so a dev build opened anywhere else never reloads itself.
		w.Header().Set("X-Site-Build", "1")
		fmt.Fprint(w, buildID)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		err, id := buildErr, buildID
		mu.RUnlock()
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, `<pre style="font:14px/1.5 monospace;padding:2rem;color:#b00020">Build failed:

%s</pre>
<script>setInterval(()=>fetch("/__build").then(r=>r.headers.get("X-Site-Build")?r.text():null).then(id=>{if(id&&id!==%q)location.reload()}),800)</script>`,
				html.EscapeString(err.Error()), id)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
	log.Printf("serving %s at http://%s (Ctrl-C to stop)", opts.OutDir, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// fingerprint summarizes the file tree so changes can be detected by polling
// without an fsnotify dependency.
func fingerprint(dirs ...string) string {
	var n int
	var latest time.Time
	for _, d := range dirs {
		filepath.WalkDir(d, func(_ string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			n++
			if info, err := e.Info(); err == nil && info.ModTime().After(latest) {
				latest = info.ModTime()
			}
			return nil
		})
	}
	return fmt.Sprintf("%d:%d", n, latest.UnixNano())
}
