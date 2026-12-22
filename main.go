package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/levifitzpatrick1/levifitzpatrick.page/internal/handlers/functions"
	handlers "github.com/levifitzpatrick1/levifitzpatrick.page/internal/handlers/pages"
	"github.com/levifitzpatrick1/levifitzpatrick.page/internal/utils/markdown"
)

//go:embed BlogMarkdowns
var embeddedBlogFS embed.FS

//go:embed web/static
var embeddedStaticFS embed.FS

type Site struct {
	Store  *markdown.PostStore
	Logger *log.Logger
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}
	addr := ":" + port

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)

	var postsFS fs.FS
	if _, err := os.Stat("BlogMarkdowns"); err == nil && os.Getenv("VERCEL") == "" {
		postsFS = os.DirFS("BlogMarkdowns")
	} else {
		sub, err := fs.Sub(embeddedBlogFS, "BlogMarkdowns")
		if err != nil {
			logger.Fatal("Failed to load embedded BlogMarkdowns: ", err)
		}
		postsFS = sub
	}

	store := markdown.NewPostStore(postsFS, logger)

	site := &Site{
		Store:  store,
		Logger: logger,
	}

	mux := http.NewServeMux()

	home := handlers.NewHomeHandler(site.Store, site.Logger)
	blog := handlers.NewBlogIndexHandler(site.Store, site.Logger)
	post := handlers.NewPostHandler(site.Store, site.Logger)
	frc := handlers.NewFRCHandler(site.Logger)

	search := functions.NewSearchHandler(site.Store, site.Logger)

	var staticHTTPFS http.FileSystem
	if _, err := os.Stat("web/static"); err == nil && os.Getenv("VERCEL") == "" {
		staticHTTPFS = http.Dir("web/static")
	} else {
		sub, err := fs.Sub(embeddedStaticFS, "web/static")
		if err != nil {
			logger.Fatal("Failed to load embedded web/static: ", err)
		}
		staticHTTPFS = http.FS(sub)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(staticHTTPFS)))

	mux.HandleFunc("/{$}", home.ServeHTTP)
	mux.HandleFunc("/blog", blog.ServeHTTP)
	mux.HandleFunc("/blog/{slug}", post.ServeHTTP)
	mux.HandleFunc("/frc", frc.ServeHTTP)

	mux.HandleFunc("/search", search.ServeHTTP)

	logger.Printf("Starting server @ %s", addr)
	err := http.ListenAndServe(addr, mux)
	if err != nil {
		logger.Fatal("ListenAndServe error: ", err)
	}

}
