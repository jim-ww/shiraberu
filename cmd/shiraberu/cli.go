package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jim-ww/shiraberu"
	"github.com/jim-ww/shiraberu/cache/jsonfile"
	"github.com/jim-ww/shiraberu/providers"
	"golang.org/x/time/rate"
)

const defaultServeAddr = "127.0.0.1:7777"

// withServeDefault inserts defaultServeAddr after a -serve flag that has no value.
func withServeDefault(args []string) []string {
	out := make([]string, 0, len(args)+1)
	for i, a := range args {
		if a == "--" {
			return append(out, args[i:]...)
		}
		out = append(out, a)
		if (a == "-serve" || a == "--serve") && (i+1 == len(args) || strings.HasPrefix(args[i+1], "-")) {
			out = append(out, defaultServeAddr)
		}
	}
	return out
}

func main() {
	flag.Usage = func() {
		fmt.Println("Usage: shiraberu [flags] query")
		fmt.Println()
		flag.PrintDefaults()
	}
	rateLimit := flag.Duration("r", time.Millisecond*200, "rate limit between requests (e.g., 200ms)")
	enabledProviders := flag.String("p", "ddg", fmt.Sprintf("comma-separated providers, all, and -name to exclude (e.g, all,-9gag or %s)", strings.Join(providers.All(), ",")))
	categoryProviderFlags := map[providers.Category]*string{}
	for _, c := range categories {
		categoryProviderFlags[c] = flag.String("p-"+string(c), "", fmt.Sprintf("comma-separated providers for %s search, all, and -name to exclude, overrides -p (e.g., %s)", c, strings.Join(providers.Supporting(c), ",")))
	}
	minResults := flag.Int("min", 0, "minimum results per search")
	maxResults := flag.Int("max", 0, "maximum results per search")
	startFromPage := flag.Int("page", 0, "starting page number")
	timeout := flag.Duration("t", 0, "request timeout (e.g., 30s)")
	format := flag.String("f", "plaintext", "output format (e.g., plaintext/json)")
	emitFields := flag.String("emit", "url", "fields to emit (title,desc,url,image,thumbnail). only works with plaintext format")
	entriesSep := flag.String("separator", "\n", "result entry separator")
	fieldsSep := flag.String("field-separator", "|", "entry fields separator")
	enableCache := flag.Bool("C", true, "enable caching")
	cachePath := flag.String("d", filepath.Join(cacheHome(), "shiraberu"), "cache directory path")
	cacheTTL := flag.Duration("ttl", 15*time.Minute, "cache entry TTL (e.g., 15m)")
	cacheMaxEntries := flag.Int("max-cache", 1000, "maximum cache entries")
	debug := flag.Bool("v", false, "verbose output")
	fetchURL := flag.String("url", "", "fetch this URL and print its content as GitHub-flavored markdown, skipping search")
	category := flag.String("c", "web", "search category: web, images or videos")
	serveAddr := flag.String("serve", "", "serve a web UI and JSON API on this address (default "+defaultServeAddr+" if given without a value)")
	block := flag.String("block", "", "comma-separated domain patterns to hide results from, added to those in "+filepath.Join(configHome(), "shiraberu", "block")+" (e.g., pinterest.*,*.quora.com)")
	boost := flag.String("boost", "", "comma-separated domain patterns to move to the top, added to those in "+filepath.Join(configHome(), "shiraberu", "boost"))
	timeRange := flag.String("time", "", "only results from the past day, week, month or year; providers that can't filter by time are skipped")
	safeSearch := flag.String("safe", "", "safe search: off, moderate or strict (default: each provider's own)")
	region := flag.String("region", "", "region as language-COUNTRY (e.g., en-US, de-DE)")
	uiDir := flag.String("ui", "", "directory with custom web UI: search.html overrides the built-in page, all files are served under /ui/")
	_ = flag.CommandLine.Parse(withServeDefault(os.Args[1:]))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if *timeout > 0 && *serveAddr == "" {
		var stop func()
		ctx, stop = context.WithDeadline(ctx, time.Now().Add(*timeout))
		defer stop()
	}

	if *fetchURL != "" {
		markdown, err := shiraberu.FetchURLAsMarkdown(ctx, providers.NewHTTPClient(), *fetchURL)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(markdown)
		os.Exit(0)
	}

	opts := []shiraberu.Option{}

	if *debug {
		opts = append(opts, shiraberu.WithDebugLogging())
	}

	if *enableCache {
		cache, err := jsonfile.New(*cachePath, *cacheTTL, *cacheMaxEntries)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cache close:", err)
		}
		defer func() {
			if err := cache.Close(); err != nil {
				log.Fatal(err)
			}
		}()
		opts = append(opts, shiraberu.WithCache(cache))
	}

	domains, err := newDomainLists(*block, filepath.Join(configHome(), "shiraberu", "block"), *boost, filepath.Join(configHome(), "shiraberu", "boost"))
	if err != nil {
		log.Fatal(err)
	}

	cat, err := parseCategory(*category)
	if err != nil {
		log.Fatal(err)
	}
	var filters providers.Filters
	if filters.Time, err = providers.ParseTimeRange(*timeRange); err != nil {
		log.Fatal(err)
	}
	if filters.Safe, err = providers.ParseSafeSearch(*safeSearch); err != nil {
		log.Fatal(err)
	}
	if filters.Region, err = providers.ParseRegion(*region); err != nil {
		log.Fatal(err)
	}
	visited := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { visited[f.Name] = true })
	defaults := map[providers.Category]providerDefault{}
	for c, list := range categoryProviderFlags {
		if visited["p-"+string(c)] {
			defaults[c] = providerDefault{list: *list, explicit: true}
		} else {
			defaults[c] = providerDefault{list: *enabledProviders, explicit: visited["p"]}
		}
	}
	providersList, err := resolveProviders(defaults[cat].list, defaults[cat].explicit, cat)
	if err != nil {
		log.Fatal(err)
	}

	if *rateLimit > 0 {
		names := []string{}
		for _, provider := range providersList {
			names = append(names, provider.Name())
		}
		if *serveAddr != "" {
			names = providers.All()
		}
		ratelimiters := map[string]*rate.Limiter{}
		for _, name := range names {
			ratelimiters[name] = rate.NewLimiter(rate.Every(*rateLimit), 1)
		}
		opts = append(opts, shiraberu.WithRatelimiters(ratelimiters))
	}

	if *serveAddr != "" {
		err := serve(ctx, *serveAddr, &server{
			uiDir:            *uiDir,
			opts:             opts,
			domains:          domains,
			defaultProviders: defaults,
			minResults:       *minResults,
			maxResults:       *maxResults,
			timeout:          *timeout,
			filters:          filters,
		})
		if err != nil {
			log.Print(err)
		}
		return
	}

	if len(flag.Args()) == 0 {
		log.Fatal("query cannot be empty")
	}
	query := strings.Join(flag.Args(), " ")
	opts = append(opts, shiraberu.WithProviders(providersList...))
	if opt := domains.option(); opt != nil {
		opts = append(opts, opt)
	}

	req := shiraberu.SearchRequest{
		Query:         query,
		MinResults:    *minResults,
		MaxResults:    *maxResults,
		StartFromPage: *startFromPage,
		Category:      cat,
		Filters:       filters,
	}

	results, err := shiraberu.Search(ctx, req, opts...)
	if err != nil {
		log.Fatal(err)
	}
	if len(results.Skipped) > 0 {
		fmt.Fprintln(os.Stderr, "skipped, can't filter by time:", strings.Join(results.Skipped, ", "))
	}

	if len(results.Results) == 0 {
		select {
		case <-ctx.Done():
			fmt.Println("requests timeout")
			os.Exit(0)
		default:
		}
		log.Fatal("no results found")
	}

	switch *format {
	case "json":
		json, err := json.Marshal(results)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(string(json))
		os.Exit(0)
	default:
		fmt.Print(formatResults(results.Results, *emitFields, *fieldsSep, *entriesSep))
	}
}

func parseProviders(list string) ([]providers.SearchProvider, error) {
	providersList := []providers.SearchProvider{}
	for str := range strings.SplitSeq(list, ",") {
		str = strings.TrimSpace(str)
		if str == "" {
			continue
		}
		provider, valid := providers.GetProviderFromString(str)
		if !valid {
			return nil, fmt.Errorf("unknown provider: %s", str)
		}
		providersList = append(providersList, provider)
	}
	if len(providersList) == 0 {
		return nil, errors.New("no providers set")
	}
	return providersList, nil
}

func parseCategory(s string) (providers.Category, error) {
	switch c := providers.Category(s); c {
	case "", providers.CategoryWeb:
		return providers.CategoryWeb, nil
	case providers.CategoryImages, providers.CategoryVideos:
		return c, nil
	}
	return "", fmt.Errorf("unknown category: %s", s)
}

// resolveProviders parses a comma-separated provider list. Unless the list was
// set explicitly, providers that don't support the category are dropped, and if
// none are left, all providers supporting it are used.
// expandProviders replaces "all" with every provider supporting c and drops
// providers prefixed with "-", e.g. "all,-9gag".
func expandProviders(list string, c providers.Category) (string, error) {
	names := []string{}
	excluded := map[string]bool{}
	for name := range strings.SplitSeq(list, ",") {
		name = strings.TrimSpace(name)
		switch {
		case name == "all":
			names = append(names, providers.Supporting(c)...)
		case strings.HasPrefix(name, "-"):
			name = strings.TrimPrefix(name, "-")
			if _, ok := providers.GetProviderFromString(name); !ok {
				return "", fmt.Errorf("unknown provider: %s", name)
			}
			excluded[name] = true
		case name != "":
			names = append(names, name)
		}
	}
	kept := []string{}
	for _, name := range names {
		if !excluded[name] && !slices.Contains(kept, name) {
			kept = append(kept, name)
		}
	}
	return strings.Join(kept, ","), nil
}

// providerDefault is the default provider list of a category.
type providerDefault struct {
	list     string // comma-separated provider names
	explicit bool   // set by the user: kept even if none of the providers support the category
}

func resolveProviders(list string, explicit bool, c providers.Category) ([]providers.SearchProvider, error) {
	list, err := expandProviders(list, c)
	if err != nil {
		return nil, err
	}
	ps, err := parseProviders(list)
	if err != nil || explicit {
		return ps, err
	}
	supported := []providers.SearchProvider{}
	for _, p := range ps {
		if _, ok := providers.SearchFuncFor(p, c); ok {
			supported = append(supported, p)
		}
	}
	if len(supported) == 0 {
		all := providers.Supporting(c)
		if len(all) == 0 {
			return nil, fmt.Errorf("%w: %s", shiraberu.ErrUnsupportedCategory, c)
		}
		return parseProviders(strings.Join(all, ","))
	}
	return supported, nil
}
