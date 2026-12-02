---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-missing-page-redirector-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-missing-page-redirector-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            redirector.New(func(c *redirector.Config) {
                c.Redirects = redirector.Rules{
                    {From: "/non-existing-page", To: "/existing-page"},
                    {From: "/old-blog/{slug}", To: "/blog/{slug}"},
                }
            }),
        },
    }
}
```

Installing the module alone does not activate it. Registration installs global middleware, so missing routes as well as explicit 404 responses are checked. Unlike PHP, no configuration file needs publishing and no separate middleware append is required.

`Config.Redirects` defaults to no rules, `Config.Redirector` to the configured rules, `Config.StatusCodes` to `[]int{404}`, and `Config.DisableMiddleware` to `false`.

Set `MISSING_PAGE_REDIRECTOR_STATUS_CODES=418,500` to select response codes, `all` for every code or `disabled` for no lookups. An absent or blank value uses 404. Invalid values fail startup. Callbacks passed to `New` run after environment defaults. An empty non-nil `StatusCodes` slice means all, while nil means disabled. This preserves the PHP distinction between an empty array and null.

For fallback-only use, set `DisableMiddleware` to true. Each application receives its own immutable static rule set. Custom redirectors must support concurrent requests.
