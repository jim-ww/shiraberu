package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/jim-ww/shiraberu"
	"github.com/jim-ww/shiraberu/providers"
)

//go:embed templates/search.html
var searchHTML string

//go:embed templates/opensearch.xml
var openSearchXML string

var (
	templateFuncs  = template.FuncMap{"crumbs": crumbs}
	searchTmpl     = template.Must(template.New("search").Funcs(templateFuncs).Parse(searchHTML))
	openSearchTmpl = texttemplate.Must(texttemplate.New("opensearch").
			Funcs(texttemplate.FuncMap{"xml": template.HTMLEscapeString}).
			Parse(openSearchXML))
)

const defaultServeTimeout = 15 * time.Second

type server struct {
	uiDir             string
	searchTmpl        *template.Template
	opts              []shiraberu.Option
	defaultProviders  string
	providersExplicit bool
	minResults        int
	maxResults        int
	timeout           time.Duration
}

// searchPage is the data passed to search.html.
type searchPage struct {
	Query     string                   // current query
	Category  string                   // current category: web, images or videos
	Tabs      []tab                    // links to the same query in each category
	Providers string                   // providers used, comma-separated
	Available []string                 // provider names supporting current category
	Selected  map[string]bool          // providers in use, keyed by name
	Page      int                      // current page, starting at 0
	Results   []providers.SearchResult // results of current page
	Error     string                   // error message, if any
	Failed    map[string]string        // errors of providers that failed, keyed by name
	Elapsed   string                   // search duration, e.g. "0.84s"
	NextURL   string                   // link to next page, empty if none
	Pages     []pageLink               // links to nearby pages, including the current one
	PrevURL   string                   // link to previous page, empty if none
}

type pageLink struct {
	Num     int // page number, starting at 1
	URL     string
	Current bool
}

type tab struct {
	Name   string
	URL    string
	Active bool
}

var categories = []providers.Category{providers.CategoryWeb, providers.CategoryImages, providers.CategoryVideos}

func serve(ctx context.Context, addr string, s *server) error {
	s.searchTmpl = searchTmpl
	if s.uiDir != "" {
		custom := filepath.Join(s.uiDir, "search.html")
		if _, err := os.Stat(custom); err == nil {
			tmpl, err := template.New("search.html").Funcs(templateFuncs).ParseFiles(custom)
			if err != nil {
				return fmt.Errorf("parse custom template: %w", err)
			}
			s.searchTmpl = tmpl
		}
	}

	mux := http.NewServeMux()
	if s.uiDir != "" {
		mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.Dir(s.uiDir))))
	}
	mux.HandleFunc("GET /{$}", s.handleSearch)
	mux.HandleFunc("GET /search", s.handleSearch)
	mux.HandleFunc("GET /opensearch.xml", s.handleOpenSearch)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("listening on http://%s", ln.Addr())
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := strings.TrimSpace(q.Get("q"))
	page, _ := strconv.Atoi(q.Get("page"))
	page = max(page, 0)
	asJSON := q.Get("f") == "json"

	fail := func(data searchPage, err error) {
		if asJSON {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		data.Error = err.Error()
		s.renderHTML(w, data)
	}

	cat, err := parseCategory(q.Get("c"))
	if err != nil {
		fail(searchPage{Query: query}, err)
		return
	}

	data := searchPage{
		Query:     query,
		Category:  string(cat),
		Available: providers.Supporting(cat),
		Page:      page,
	}
	for _, c := range categories {
		data.Tabs = append(data.Tabs, tab{Name: string(c), URL: pageURL(query, "", c, 0), Active: c == cat})
	}

	providersParam := strings.Join(q["p"], ",")
	explicit := providersParam != "" || s.providersExplicit
	if providersParam == "" {
		providersParam = s.defaultProviders
	}
	providersList, err := resolveProviders(providersParam, explicit, cat)
	if err != nil {
		data.Providers = providersParam
		fail(data, err)
		return
	}
	names := make([]string, len(providersList))
	data.Selected = make(map[string]bool, len(providersList))
	for i, p := range providersList {
		names[i] = p.Name()
		data.Selected[names[i]] = true
	}
	data.Providers = strings.Join(names, ",")

	if query == "" {
		if asJSON {
			http.Error(w, "query cannot be empty", http.StatusBadRequest)
			return
		}
		s.renderHTML(w, data)
		return
	}

	timeout := s.timeout
	if timeout <= 0 {
		timeout = defaultServeTimeout
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	req := shiraberu.SearchRequest{
		Query:         query,
		MinResults:    s.minResults,
		MaxResults:    s.maxResults,
		StartFromPage: page,
		Category:      cat,
	}
	opts := append(append([]shiraberu.Option{}, s.opts...), shiraberu.WithProviders(providersList...))
	start := time.Now()
	resp, err := shiraberu.Search(ctx, req, opts...)
	data.Elapsed = fmt.Sprintf("%.2fs", time.Since(start).Seconds())
	data.Failed = resp.Errors
	if errors.Is(err, shiraberu.ErrUnsupportedCategory) {
		fail(data, err)
		return
	}
	if err != nil && len(resp.Results) == 0 {
		data.Error = err.Error()
	}

	if asJSON {
		w.Header().Set("Content-Type", "application/json")
		if data.Error != "" {
			w.WriteHeader(http.StatusBadGateway)
		}
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	data.Results = resp.Results
	if len(resp.Results) == 0 && data.Error == "" {
		data.Error = "no results found"
	}
	if len(resp.Results) > 0 {
		data.NextURL = pageURL(query, strings.Join(q["p"], ","), cat, page+1)
	}
	if page > 0 {
		data.PrevURL = pageURL(query, strings.Join(q["p"], ","), cat, page-1)
	}
	last := page
	if data.NextURL != "" {
		last++
	}
	for i := max(0, page-4); i <= last; i++ {
		data.Pages = append(data.Pages, pageLink{Num: i + 1, URL: pageURL(query, strings.Join(q["p"], ","), cat, i), Current: i == page})
	}
	s.renderHTML(w, data)
}

func (s *server) renderHTML(w http.ResponseWriter, data searchPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.searchTmpl.Execute(w, data); err != nil {
		log.Println("render search page:", err)
	}
}

func (s *server) handleOpenSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/opensearchdescription+xml")
	if err := openSearchTmpl.Execute(w, map[string]string{"Base": "http://" + r.Host}); err != nil {
		log.Println("render opensearch:", err)
	}
}

func pageURL(query, providersParam string, cat providers.Category, page int) string {
	v := url.Values{"q": {query}}
	if providersParam != "" {
		v.Set("p", providersParam)
	}
	if cat != providers.CategoryWeb {
		v.Set("c", string(cat))
	}
	if page > 0 {
		v.Set("page", strconv.Itoa(page))
	}
	return "/search?" + v.Encode()
}

// urlCrumbs is a URL split for display: host without "www." and decoded path segments.
type urlCrumbs struct {
	Host string
	Path []string
}

func crumbs(rawURL string) urlCrumbs {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return urlCrumbs{Host: rawURL}
	}
	c := urlCrumbs{Host: strings.TrimPrefix(u.Host, "www.")}
	for seg := range strings.SplitSeq(u.Path, "/") {
		if seg == "" {
			continue
		}
		if dec, err := url.PathUnescape(seg); err == nil {
			seg = dec
		}
		c.Path = append(c.Path, seg)
	}
	return c
}
