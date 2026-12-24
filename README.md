# 調べる · shiraberu

> *"to search"* — a multi-engine search aggregator written in Go

Query DuckDuckGo, Startpage, Bing, Brave, and more in parallel. Results are deduplicated, merged, and returned as a clean sorted list. **No API keys required** — it scrapes the engines' web interfaces directly.

Use it as a CLI tool, a local search engine for your browser, or import it as a Go library.

---

## Features

- **Parallel search** across multiple providers simultaneously
- **Web search:** DuckDuckGo, Startpage, Bing, Yahoo, Brave, Wikipedia, Yandex; posts from Reddit, Lemmy, Gab, Minds, Tumblr, desuarchive
- **Image search:** Bing, Yandex, Wikimedia Commons, Openverse, Internet Archive, DeviantArt, 9GAG; posts from Reddit, Lemmy, Gab, Minds, Tumblr, desuarchive
- **Video search:** Bing, DuckDuckGo, Yandex, Wikimedia Commons, Internet Archive, SepiaSearch (PeerTube), Odysee, BitChute, Invidious, Piped, Niconico, Bilibili, Dailymotion, 9GAG; posts from Reddit, Lemmy, Gab, Minds, Tumblr
- **Deduplication** across provider results
- **Caching** with configurable TTL and max entries
- **Rate limiting** per provider
- **Flexible output:** human-readable plaintext or machine-readable JSON
- **Browser search engine:** local web UI with OpenSearch support, JSON API, and fully customizable templates

---

## Quick Start

```bash
go install github.com/jim-ww/shiraberu/cmd/shiraberu@latest
shiraberu golang concurrency
```

Or with Nix:

```bash
nix run github:jim-ww/shiraberu golang concurrency
```

---

## CLI Usage

```
Usage: shiraberu [flags] query

Flags:
  -p string          comma-separated providers (default "ddg")
                     web: ddg, startpage, yahoo, brave, wikipedia, yandex,
                          reddit, lemmy, gab, minds, tumblr, desuarchive
                     images: yandex, commons, openverse, archive, deviantart, 9gag,
                             reddit, lemmy, gab, minds, tumblr, desuarchive
                     videos: ddg, yandex, commons, archive, sepiasearch, odysee, bitchute,
                             invidious, piped, niconico, bilibili, dailymotion, 9gag,
                             reddit, lemmy, gab, minds, tumblr
  -p-web, -p-images, -p-videos string
                     providers for one category, overrides -p
                     "all" selects every provider of the category, "-name" excludes one
                     (e.g. -p-images all,-9gag,-gab)
  -c string          search category: web, images or videos (default "web")
                     without -p, providers that don't support the category are skipped
  -f string          output format: plaintext or json (default "plaintext")
  -max int           maximum results to return (0 = unlimited)
  -min int           minimum results before stopping requests (0 = unlimited)
  -C                 enable caching (default true)
  -d string          cache directory (default: XDG_CACHE_HOME/shiraberu)
  -ttl duration      cache entry TTL (default 15m)
  -max-cache int     maximum cache entries (default 1000)
  -r duration        rate limit between requests (default 200ms)
  -t duration        request timeout
  -separator string        result separator (default "\n")
  -field-separator string  field separator within a result (default "|")
  -emit string       fields to show: title, desc, url, image, thumbnail (plaintext only) (default "url")
  -url string        fetch this URL and print its content as GitHub-flavored markdown, skipping search
  -serve string      serve a web UI and JSON API on this address (default 127.0.0.1:7777 if given without a value)
  -ui string         directory with custom web UI (see below)
  -time string       only results from the past day, week, month or year (see Filters)
  -safe string       safe search: off, moderate or strict (default: each provider's own)
  -region string     region as language-COUNTRY, e.g. en-US or de-DE
  -block string      comma-separated domain patterns to hide results from (see Domain rules)
  -boost string      comma-separated domain patterns to move to the top
  -v                 verbose output
```

### Examples

Search with two providers, return 10 results as JSON:

```bash
shiraberu -p ddg,startpage -max 10 -f json "learn go"
```

Throttle to 1 req/sec, show only title and URL:

```bash
shiraberu -p ddg -r 1s -emit title,url -field-separator " -> " "learn go"
```

Run as a local search engine for your browser:

```bash
shiraberu -serve -p ddg,brave
```

Open `http://127.0.0.1:7777` and add it as a search engine (it advertises itself via OpenSearch), or add it manually with `http://127.0.0.1:7777/search?q=%s`. Per-request params: `q`, `c` (category), `p` (providers), `page`, `f=json`, `sel=all` (redirect to all providers of the category), `sel=none` (show the provider list with none selected, without searching), `view=grid` or `view=list` (video results layout, remembered in a cookie), `time`, `safe` and `region` (filters, default to the flags).

#### Custom UI

Point `-ui` at a directory to replace the built-in page:

```bash
shiraberu -serve 127.0.0.1:7777 -ui ~/.config/shiraberu/ui
```

- `search.html` in that directory replaces the built-in page. It is a Go [`html/template`](https://pkg.go.dev/html/template); start from [the built-in one](cmd/shiraberu/templates/search.html).
- If `search.html` defines `head`, `result` and `foot` blocks, results are streamed: `head` is sent first, then `result` for each result as it arrives (with the result's fields plus `.Category`, `.Query` and `.Index`, its position on the page from 0), then `foot`. Otherwise the whole page is rendered once the search finishes.
- `read.html` replaces the text view at `/read?url=...`, which shows a page's content as plain HTML. Its fields are `.URL`, `.Content`, `.Error` and `.Back` (link to the results it was opened from).
- Every file in the directory is served under `/ui/` (e.g. `/ui/style.css`).

Template data:

| Field        | Description                                              |
|--------------|----------------------------------------------------------|
| `.Query`     | current query                                            |
| `.Category`  | current category: `web`, `images` or `videos`            |
| `.Tabs`      | links to the query in each category, each with `.Name`, `.URL`, `.Active` |
| `.Providers` | providers used, comma-separated                          |
| `.Available` | provider names supporting current category               |
| `.Selected`  | map of providers in use, keyed by name                   |
| `.Page`      | current page, starting at 0                              |
| `.Results`   | results, each with `.Title`, `.URL`, `.Description`, `.Provider`, `.AlsoFrom` (other providers that returned it), `.Boosted`, `.Page`, `.Position`; images and videos also have `.Thumbnail`, images `.ImageURL`, `.Width`, `.Height`, videos `.Duration`, `.Author`, `.Published` |
| `.Error`     | error message, if any                                    |
| `.Failed`    | map of provider name to error, for providers that failed |
| `.Elapsed`   | search duration, e.g. `0.84s`                            |
| `.Counts`    | results per provider, each with `.Name` and `.N`, only providers with results |
| `.LateAlso`  | other providers found for results already streamed, each with `.Index` and `.Names` (comma-separated) |
| `.JSONURL`   | link to the current page as JSON                         |
| `.Time`, `.Safe`, `.Region` | filters in use, empty if none          |
| `.TimeLinks`, `.SafeLinks` | links to the query with each time range and safe search level, each with `.Name`, `.URL`, `.Active` |
| `.Regions`   | regions to choose from, including the one in use         |
| `.Skipped`   | providers left out because they can't filter by the time range |
| `.NextURL`   | link to next page, empty if none                         |
| `.PrevURL`   | link to previous page, empty if none                     |
| `.PrevPage`, `.NextPage` | `page` parameter of the previous and next page |
| `.Picking`   | providers are being chosen: none selected and no search made |
| `.AllURL`    | link to the query with all providers of the category, empty if all are used |
| `.Pages`     | links to nearby pages, each with `.Num` (from 1), `.Index` (`page` parameter, from 0), `.URL`, `.Current` |
| `.Grid`      | video results are shown as a grid; `.GridURL` and `.ListURL` switch the view |

Template functions: `crumbs URL` splits a URL for display into `.Host` (without `www.`) and `.Path` (decoded path segments); `add a b` returns `a + b`.

For a fully custom frontend, use the JSON API (`/search?q=...&f=json`) instead.

### Filters

`-time`, `-safe` and `-region` are applied by the providers that support them (see [Available Providers](#available-providers)). With a time range set, providers that can't filter by it are skipped, so every result is recent; they are listed in `skipped` in JSON and on stderr. Safe search and region are ignored by providers without them. In the web UI they are set per search, with the flags as defaults.

### Domain rules

Hide results from some domains and move others to the top with `-block` and `-boost`, or list patterns in `~/.config/shiraberu/block` and `~/.config/shiraberu/boost` (`$XDG_CONFIG_HOME`), one per line, `#` starting a comment. Patterns from flags and files are combined. The web server reads the files again when they change.

A pattern matches a host (without `www.`) or any of its parent domains, and `*` matches any characters:

```
pinterest.*      # www.pinterest.com, pinterest.co.uk
quora.com        # quora.com, es.quora.com
*.fandom.com     # any subdomain of fandom.com, not fandom.com itself
```

Boosted results keep their relative order and are marked with `"boosted": true` in JSON.

Fetch a page and print it as GitHub-flavored markdown:

```bash
shiraberu -url https://go.dev/
```

### Output Format

**Plaintext** (default) — one result per line:

```
The Go Programming Language | Official site for the Go language | https://go.dev/
```

Control layout with `-separator` (between results) and `-field-separator` (between fields). Choose which fields to show with `-emit url,title,desc`.

**JSON** — single object with results array plus metadata:

```json
{
  "results": [
    {
      "title": "The Go Programming Language",
      "url": "https://go.dev/",
      "description": "Go is an open source programming language...",
      "page": 0,
      "position": 0,
      "provider": "duckduckgo",
      "also_from": ["brave"]
    }
  ],
  "has_more": true,
  "requests_made": 2,
  "errors": { "startpage": "malformed response" },
  "skipped": ["wikipedia"]
}
```

`errors` lists providers that failed, and is omitted when none did. `skipped` lists providers left out because they can't apply the time range. `also_from` lists other providers that returned the same result.

---

## Installation

**Via `go install`:**

```bash
go install github.com/jim-ww/shiraberu/cmd/shiraberu@latest
```

**Build from source:**

```bash
git clone https://github.com/jim-ww/shiraberu.git
cd shiraberu
go build ./cmd/shiraberu
sudo mv shiraberu /usr/local/bin/
```

**Pre-built binaries** for Linux, macOS, and Windows are available on the [Releases](https://github.com/jim-ww/shiraberu/releases) page.

**Home Manager:** the flake provides a module that installs shiraberu and runs the web UI as a systemd user service.

```nix
{
  inputs.shiraberu.url = "github:jim-ww/shiraberu";

  # in your Home Manager configuration
  imports = [ inputs.shiraberu.homeManagerModules.default ];

  services.shiraberu = {
    enable = true;
    address = "127.0.0.1:7777";
    providers = {
      web = [ "ddg" "brave" "yahoo" ];
      images = [ "all" ];
      videos = [ "all" "-bilibili" "-niconico" ];
      # default = [ "ddg" ];  # for categories without their own list
    };
    timeout = "10s";
    cache.ttl = "1h";
    domains.block = [ "pinterest.*" ];
    region = "en-US";
    safeSearch = "moderate";
    # ui = ./shiraberu-ui;  # custom search.html / read.html
  };
}
```

Other options: `rateLimit`, `minResults`, `maxResults`, `cache.enable`, `cache.directory`, `cache.maxEntries`, `extraArgs`, `package`. See [nix/hm-module.nix](nix/hm-module.nix).

---

## Library Usage

### Aggregated search across multiple providers

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/jim-ww/shiraberu"
    "github.com/jim-ww/shiraberu/cache/jsonfile"
    "github.com/jim-ww/shiraberu/providers"
    "golang.org/x/time/rate"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    cache, _ := jsonfile.New("./cache", 15*time.Minute, 1000)
    defer cache.Close()

    ddg := providers.NewDuckDuckGo(providers.NewHTTPClient())

    lims := map[string]*rate.Limiter{
        ddg.Name(): rate.NewLimiter(rate.Every(1*time.Second), 1),
    }

    resp, err := shiraberu.Search(ctx, shiraberu.SearchRequest{
        Query:      "golang",
        MaxResults: 10,
        MinResults: 3,
    },
        shiraberu.WithProviders(ddg),
        shiraberu.WithCache(cache),
        shiraberu.WithRatelimiters(lims),
    )
    if err != nil {
        panic(err)
    }

    for _, r := range resp.Results {
        fmt.Printf("%s\n  %s\n", r.Title, r.URL)
    }
}
```

> **Note:** Caching, rate limiting, and debug logging are disabled by default in library mode. Attach them explicitly via option functions.

### Using a single provider directly

Every provider can be used standalone without the aggregator:

```go
package main

import (
    "context"
    "fmt"

    "github.com/jim-ww/shiraberu/providers"
)

func main() {
    client := providers.NewHTTPClient()
    startpage := providers.NewStartpage(
        client,
        providers.WithStartpageLanguage("english"),
        providers.WithStartpageSafeSearch(1),
    )

    results, err := startpage.Search(context.Background(), "hacker news", 0)
    if err != nil {
        panic(err)
    }

    for _, r := range results {
        fmt.Printf("%s - %s\n", r.Title, r.URL)
    }
}
```

### Fetching a URL as markdown

```go
package main

import (
    "context"
    "fmt"

    "github.com/jim-ww/shiraberu"
    "github.com/jim-ww/shiraberu/providers"
)

func main() {
    markdown, err := shiraberu.FetchURLAsMarkdown(context.Background(), providers.NewHTTPClient(), "https://go.dev/")
    if err != nil {
        panic(err)
    }

    fmt.Println(markdown)
}
```

Each provider may expose its own configuration options — see the [`providers`](./providers) package for details.

---

## Available Providers

Bing is left out for now, as it serves unrelated results to clients it takes for bots; `providers.NewBing` can still be used from the library.

| Flag | Provider | Categories | Time filter | Safe search | Region |
|---|---|---|---|---|---|
| `ddg` | DuckDuckGo | web, videos | web; videos up to a month | ✓ | ✓ |
| `startpage` | Startpage | web | ✓ | ✓ | ✓ |
| `yahoo` | Yahoo | web | up to a month | ✓ | ✓ |
| `brave` | Brave Search | web | ✓ | ✓ | ✓ |
| `yandex` | Yandex | web, images, videos | web | ✓ | web |
| `wikipedia` | Wikipedia | web |  |  | ✓ (language) |
| `reddit` | Reddit | web, images, videos | ✓ | off only |  |
| `lemmy` | Lemmy | web, images, videos | ✓ |  |  |
| `gab` | Gab | web, images, videos |  |  |  |
| `minds` | Minds | web, images, videos |  | off only |  |
| `tumblr` | Tumblr | web, images, videos | ✓ |  |  |
| `desuarchive` | Desuarchive | web, images | ✓ |  |  |
| `9gag` | 9GAG | images, videos |  |  |  |
| `commons` | Wikimedia Commons | images, videos | ✓ |  |  |
| `openverse` | Openverse | images |  | ✓ |  |
| `archive` | Internet Archive | images, videos | ✓ |  |  |
| `deviantart` | DeviantArt | images |  |  |  |
| `sepiasearch` | SepiaSearch | videos | ✓ | ✓ | ✓ (language) |
| `odysee` | Odysee | videos | ✓ | ✓ |  |
| `bitchute` | BitChute | videos |  |  |  |
| `invidious` | Invidious (YouTube) | videos | ✓ |  | ✓ |
| `piped` | Piped (YouTube) | videos |  |  |  |
| `niconico` | Niconico | videos | ✓ |  |  |
| `bilibili` | Bilibili | videos | ✓ |  |  |
| `dailymotion` | Dailymotion | videos | ✓ | ✓ | ✓ (language) |

---

## Contributing

Adding a new provider means implementing the `SearchProvider` interface. To support filters, read them with `providers.FiltersFrom(ctx)` and implement `FiltersTime` if the provider can limit results to a time range. See the existing providers in [`providers/`](./providers) for examples. Pull requests are welcome.

---

## Support the Project

If shiraberu saves you time, consider a small donation:

**Monero (XMR)**
```
83YGRqP8uHed6NeegZQeX9ccCxbzoRHHEEi7pTwk4aqdJZEVXXA6NWtetnsEM2v33zFBBt3Rp6DNhU9qhJEGPspU14yN8t7
```

---

## License

Licensed under the [GNU Affero General Public License v3 (AGPLv3)](./LICENSE).
Free to use, study, share, and modify — provided you keep the same freedoms for others.
