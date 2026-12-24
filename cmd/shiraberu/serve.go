package main

import (
	"bytes"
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
	"slices"
	"strconv"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/jim-ww/shiraberu"
	"github.com/jim-ww/shiraberu/providers"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed templates/search.html
var searchHTML string

//go:embed templates/read.html
var readHTML string

//go:embed templates/favicon.svg
var faviconSVG []byte

//go:embed templates/opensearch.xml
var openSearchXML string

var (
	templateFuncs  = template.FuncMap{"crumbs": crumbs, "add": func(a, b int) int { return a + b }}
	searchTmpl     = template.Must(template.New("search").Funcs(templateFuncs).Parse(searchHTML))
	readTmpl       = template.Must(template.New("read").Funcs(templateFuncs).Parse(readHTML))
	openSearchTmpl = texttemplate.Must(texttemplate.New("opensearch").
			Funcs(texttemplate.FuncMap{"xml": template.HTMLEscapeString}).
			Parse(openSearchXML))
)

const defaultServeTimeout = 15 * time.Second

type server struct {
	uiDir            string
	searchTmpl       *template.Template
	readTmpl         *template.Template
	client           *providers.HTTPClient
	opts             []shiraberu.Option
	domains          *domainLists // nil if not used
	defaultProviders map[providers.Category]providerDefault
	minResults       int
	maxResults       int
	timeout          time.Duration
	filters          providers.Filters // defaults, overridden by request parameters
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
	Counts    []providerCount          // results per provider, in provider order, only those with results
	LateAlso  []lateAlso               // other providers found for results already streamed
	NextURL   string                   // link to next page, empty if none
	Pages     []pageLink               // links to nearby pages, including the current one
	PrevPage  int                      // page parameter of the previous page
	NextPage  int                      // page parameter of the next page
	AllURL    string                   // link to the query with all providers of the category, empty if already used
	Picking   bool                     // providers are being chosen: none selected and no search made
	PrevURL   string                   // link to previous page, empty if none
	Grid      bool                     // results are shown as a grid instead of a list
	GridURL   string                   // link to the current page shown as a grid
	ListURL   string                   // link to the current page shown as a list
	JSONURL   string                   // link to the current page as JSON
	Time      string                   // time range in use: day, week, month, year or empty
	Safe      string                   // safe search in use: off, moderate, strict or empty for providers' defaults
	Region    string                   // region in use, e.g. en-US, or empty
	Regions   []string                 // regions to choose from, including the one in use
	TimeLinks []tab                    // links to the query with each time range
	SafeLinks []tab                    // links to the query with each safe search level
	Skipped   []string                 // providers left out because they can't filter by the time range
}

// lateAlso lists the other providers of a streamed result, found after it was sent.
type lateAlso struct {
	Index int    // index of the result, as in resultItem
	Names string // comma-separated provider names
}

type providerCount struct {
	Name string
	N    int
}

// countByProvider returns the number of results of each provider in names, in that order,
// leaving out providers without results.
func countByProvider(results []providers.SearchResult, names []string) []providerCount {
	n := map[string]int{}
	for _, r := range results {
		n[r.Provider]++
	}
	counts := []providerCount{}
	for _, name := range names {
		if n[name] > 0 {
			counts = append(counts, providerCount{name, n[name]})
		}
	}
	return counts
}

type pageLink struct {
	Num     int // page number, starting at 1
	Index   int // page parameter, starting at 0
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
	var err error
	if s.searchTmpl, err = loadTemplate(s.uiDir, "search.html", searchTmpl); err != nil {
		return err
	}
	if s.readTmpl, err = loadTemplate(s.uiDir, "read.html", readTmpl); err != nil {
		return err
	}
	s.client = providers.NewHTTPClient()

	mux := http.NewServeMux()
	if s.uiDir != "" {
		mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.Dir(s.uiDir))))
	}
	mux.HandleFunc("GET /{$}", s.handleSearch)
	mux.HandleFunc("GET /search", s.handleSearch)
	mux.HandleFunc("GET /read", s.handleRead)
	mux.HandleFunc("GET /opensearch.xml", s.handleOpenSearch)
	mux.HandleFunc("GET /favicon.svg", handleFavicon)
	mux.HandleFunc("GET /favicon.ico", handleFavicon)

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
	grid := viewGrid(w, r)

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

	filters, keep, err := s.requestFilters(q)
	if err != nil {
		fail(searchPage{Query: query, Category: string(cat)}, err)
		return
	}

	data := searchPage{
		Query:     query,
		Category:  string(cat),
		Available: providers.Supporting(cat),
		Page:      page,
		Grid:      grid,
		GridURL:   withParam(r.URL, "view", "grid"),
		ListURL:   withParam(r.URL, "view", "list"),
		JSONURL:   withParam(r.URL, "f", "json"),
		Time:      string(filters.Time),
		Safe:      string(filters.Safe),
		Region:    filters.Region,
		Regions:   regionChoices(filters.Region),
	}
	for _, t := range []providers.TimeRange{providers.AnyTime, providers.PastDay, providers.PastWeek, providers.PastMonth, providers.PastYear} {
		name := string(t)
		if t == providers.AnyTime {
			name = "any time"
		}
		data.TimeLinks = append(data.TimeLinks, tab{Name: name, URL: withParam(r.URL, "time", string(t)), Active: t == filters.Time})
	}
	for _, v := range []providers.SafeSearch{providers.SafeDefault, providers.SafeOff, providers.SafeModerate, providers.SafeStrict} {
		name := string(v)
		if v == providers.SafeDefault {
			name = "default"
		}
		data.SafeLinks = append(data.SafeLinks, tab{Name: name, URL: withParam(r.URL, "safe", string(v)), Active: v == filters.Safe})
	}
	for _, c := range categories {
		data.Tabs = append(data.Tabs, tab{Name: string(c), URL: pageURL(query, "", c, 0, keep), Active: c == cat})
	}

	switch q.Get("sel") {
	case "all":
		http.Redirect(w, r, pageURL(query, strings.Join(data.Available, ","), cat, 0, keep), http.StatusSeeOther)
		return
	case "none":
		data.Picking = true
		data.Selected = map[string]bool{}
		s.renderHTML(w, data)
		return
	}

	providersParam := strings.Join(q["p"], ",")
	def := s.defaultProviders[cat]
	explicit := providersParam != "" || def.explicit
	if providersParam == "" {
		providersParam = def.list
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

	ctx, cancel := context.WithTimeout(r.Context(), s.timeoutOrDefault())
	defer cancel()

	req := shiraberu.SearchRequest{
		Query:         query,
		MinResults:    s.minResults,
		MaxResults:    s.maxResults,
		StartFromPage: page,
		Category:      cat,
		Filters:       filters,
	}
	opts := append(append([]shiraberu.Option{}, s.opts...), shiraberu.WithProviders(providersList...))
	if s.domains != nil {
		if opt := s.domains.option(); opt != nil {
			opts = append(opts, opt)
		}
	}
	streaming := !asJSON && s.streams()
	type sent struct{ index, also int } // position of a streamed result and its number of AlsoFrom when sent
	streamed := map[string]sent{}       // by resultKey
	if streaming {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.render(w, "head", data)
		opts = append(opts, shiraberu.WithOnResult(func(r providers.SearchResult) {
			i := len(streamed)
			streamed[resultKey(r)] = sent{i, len(r.AlsoFrom)}
			s.render(w, "result", resultItem{r, data.Category, data.Query, i})
		}))
	}
	start := time.Now()
	resp, err := shiraberu.Search(ctx, req, opts...)
	data.Elapsed = fmt.Sprintf("%.2fs", time.Since(start).Seconds())
	data.Failed = resp.Errors
	data.Skipped = resp.Skipped
	if errors.Is(err, shiraberu.ErrUnsupportedCategory) && !streaming {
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
	data.Counts = countByProvider(resp.Results, names)
	for _, r := range resp.Results {
		if sr, ok := streamed[resultKey(r)]; ok && len(r.AlsoFrom) > sr.also {
			data.LateAlso = append(data.LateAlso, lateAlso{sr.index, strings.Join(r.AlsoFrom[sr.also:], ", ")})
		}
	}
	if len(providersList) < len(data.Available) {
		data.AllURL = pageURL(query, strings.Join(data.Available, ","), cat, 0, keep)
	}
	if len(resp.Results) > 0 {
		data.NextURL = pageURL(query, strings.Join(q["p"], ","), cat, page+1, keep)
	}
	if page > 0 {
		data.PrevURL = pageURL(query, strings.Join(q["p"], ","), cat, page-1, keep)
	}
	data.PrevPage, data.NextPage = page-1, page+1
	last := page
	if data.NextURL != "" {
		last++
	}
	for i := max(0, page-4); i <= last; i++ {
		data.Pages = append(data.Pages, pageLink{Num: i + 1, Index: i, URL: pageURL(query, strings.Join(q["p"], ","), cat, i, keep), Current: i == page})
	}
	if streaming {
		s.render(w, "foot", data)
		return
	}
	s.renderHTML(w, data)
}

// requestFilters returns the search filters of the request, falling back to the
// server's defaults, and the filter parameters set in the request.
func (s *server) requestFilters(q url.Values) (providers.Filters, url.Values, error) {
	f := s.filters
	keep := url.Values{}
	var err error
	if q.Has("time") {
		keep.Set("time", q.Get("time"))
		if f.Time, err = providers.ParseTimeRange(q.Get("time")); err != nil {
			return f, nil, err
		}
	}
	if q.Has("safe") {
		keep.Set("safe", q.Get("safe"))
		if f.Safe, err = providers.ParseSafeSearch(q.Get("safe")); err != nil {
			return f, nil, err
		}
	}
	if q.Has("region") {
		keep.Set("region", q.Get("region"))
		if f.Region, err = providers.ParseRegion(q.Get("region")); err != nil {
			return f, nil, err
		}
	}
	return f, keep, nil
}

var commonRegions = []string{"en-US", "en-GB", "en-CA", "en-AU", "en-IN", "de-DE", "fr-FR", "es-ES", "it-IT", "nl-NL", "pl-PL", "pt-BR", "sv-SE", "tr-TR", "ru-RU", "ja-JP", "ko-KR", "zh-CN"}

// regionChoices returns the regions offered in the page, including current.
func regionChoices(current string) []string {
	if current == "" || slices.Contains(commonRegions, current) {
		return commonRegions
	}
	return append([]string{current}, commonRegions...)
}

// viewGrid reports whether results should be shown as a grid, the default. The view
// parameter, if given, is remembered in a cookie for later pages.
func viewGrid(w http.ResponseWriter, r *http.Request) bool {
	view := r.URL.Query().Get("view")
	switch view {
	case "list", "grid":
		http.SetCookie(w, &http.Cookie{Name: "view", Value: view, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
	default:
		if c, err := r.Cookie("view"); err == nil {
			view = c.Value
		}
	}
	return view != "list"
}

// withParam returns u as a path and query with the parameter key set to value.
func withParam(u *url.URL, key, value string) string {
	q := u.Query()
	q.Set(key, value)
	return u.Path + "?" + q.Encode()
}

// resultItem is the data passed to the "result" block of search.html.
type resultItem struct {
	providers.SearchResult
	Category string // current category: web, images or videos
	Query    string // current query
	Index    int    // position of the result on the page, starting at 0
}

// resultKey identifies a result among those of a search.
func resultKey(r providers.SearchResult) string {
	return r.URL + "\x00" + r.ImageURL
}

// streams reports whether search.html defines the blocks needed to send
// results as they arrive.
func (s *server) streams() bool {
	return s.searchTmpl.Lookup("head") != nil && s.searchTmpl.Lookup("result") != nil && s.searchTmpl.Lookup("foot") != nil
}

// render executes a block of search.html and flushes it to the client.
func (s *server) render(w http.ResponseWriter, block string, data any) {
	if err := s.searchTmpl.ExecuteTemplate(w, block, data); err != nil {
		log.Printf("render search page %s: %v", block, err)
	}
	_ = http.NewResponseController(w).Flush()
}

// renderHTML renders a whole search page at once.
func (s *server) renderHTML(w http.ResponseWriter, data searchPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !s.streams() {
		if err := s.searchTmpl.Execute(w, data); err != nil {
			log.Println("render search page:", err)
		}
		return
	}
	s.render(w, "head", data)
	for i, r := range data.Results {
		s.render(w, "result", resultItem{r, data.Category, data.Query, i})
	}
	s.render(w, "foot", data)
}

// readPage is the data passed to read.html.
type readPage struct {
	URL     string        // page URL
	Content template.HTML // page content converted to HTML
	Error   string        // error message, if any
	Back    string        // link to the search results the page was opened from, if any
}

func (s *server) handleRead(w http.ResponseWriter, r *http.Request) {
	data := readPage{URL: r.URL.Query().Get("url")}
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Host == r.Host && ref.Path == "/search" {
		data.Back = ref.RequestURI()
	}
	if u, err := url.Parse(data.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		data.Error = "url must be an http or https link"
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), s.timeoutOrDefault())
		defer cancel()
		data.Content, err = readURL(ctx, s.client, data.URL)
		if err != nil {
			data.Error = err.Error()
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src * data:; style-src 'unsafe-inline'")
	if err := s.readTmpl.Execute(w, data); err != nil {
		log.Println("render read page:", err)
	}
}

// readURL fetches a page and renders its content as HTML. Raw HTML and
// unsafe links are dropped by goldmark.
func readURL(ctx context.Context, client *providers.HTTPClient, pageURL string) (template.HTML, error) {
	md, err := shiraberu.FetchURLAsMarkdown(ctx, client, pageURL)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := goldmark.New(goldmark.WithExtensions(extension.GFM)).Convert([]byte(md), &buf); err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}
	return template.HTML(buf.String()), nil
}

// loadTemplate returns the template name from dir if it exists, else fallback.
func loadTemplate(dir, name string, fallback *template.Template) (*template.Template, error) {
	if dir == "" {
		return fallback, nil
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err != nil {
		return fallback, nil
	}
	tmpl, err := template.New(name).Funcs(templateFuncs).ParseFiles(path)
	if err != nil {
		return nil, fmt.Errorf("parse custom template: %w", err)
	}
	return tmpl, nil
}

func handleFavicon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "max-age=86400")
	_, _ = w.Write(faviconSVG)
}

func (s *server) handleOpenSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/opensearchdescription+xml")
	if err := openSearchTmpl.Execute(w, map[string]string{"Base": "http://" + r.Host}); err != nil {
		log.Println("render opensearch:", err)
	}
}

func (s *server) timeoutOrDefault() time.Duration {
	if s.timeout > 0 {
		return s.timeout
	}
	return defaultServeTimeout
}

func pageURL(query, providersParam string, cat providers.Category, page int, keep url.Values) string {
	v := url.Values{"q": {query}}
	for k, vs := range keep {
		v[k] = vs
	}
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
