package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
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
	searchTmpl     = template.Must(template.New("search").Parse(searchHTML))
	openSearchTmpl = texttemplate.Must(texttemplate.New("opensearch").
			Funcs(texttemplate.FuncMap{"xml": template.HTMLEscapeString}).
			Parse(openSearchXML))
)

const defaultServeTimeout = 15 * time.Second

type server struct {
	opts             []shiraberu.Option
	defaultProviders string
	minResults       int
	maxResults       int
	timeout          time.Duration
}

type searchPage struct {
	Query     string
	Providers string
	Page      int
	Results   []providers.SearchResult
	Error     string
	NextURL   string
	PrevURL   string
}

func serve(ctx context.Context, addr string, s *server) error {
	mux := http.NewServeMux()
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

	log.Printf("listening on http://%s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := strings.TrimSpace(q.Get("q"))
	providersParam := q.Get("p")
	if providersParam == "" {
		providersParam = s.defaultProviders
	}
	page, _ := strconv.Atoi(q.Get("page"))
	page = max(page, 0)
	asJSON := q.Get("f") == "json"

	data := searchPage{Query: query, Providers: providersParam, Page: page}

	if query == "" {
		if asJSON {
			http.Error(w, "query cannot be empty", http.StatusBadRequest)
			return
		}
		s.renderHTML(w, data)
		return
	}

	providersList, err := parseProviders(providersParam)
	if err != nil {
		if asJSON {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		data.Error = err.Error()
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
	}
	opts := append(append([]shiraberu.Option{}, s.opts...), shiraberu.WithProviders(providersList...))
	resp, err := shiraberu.Search(ctx, req, opts...)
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
		data.NextURL = pageURL(query, q.Get("p"), page+1)
	}
	if page > 0 {
		data.PrevURL = pageURL(query, q.Get("p"), page-1)
	}
	s.renderHTML(w, data)
}

func (s *server) renderHTML(w http.ResponseWriter, data searchPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := searchTmpl.Execute(w, data); err != nil {
		log.Println("render search page:", err)
	}
}

func (s *server) handleOpenSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/opensearchdescription+xml")
	if err := openSearchTmpl.Execute(w, map[string]string{"Base": "http://" + r.Host}); err != nil {
		log.Println("render opensearch:", err)
	}
}

func pageURL(query, providersParam string, page int) string {
	v := url.Values{"q": {query}}
	if providersParam != "" {
		v.Set("p", providersParam)
	}
	if page > 0 {
		v.Set("page", strconv.Itoa(page))
	}
	return "/search?" + v.Encode()
}
