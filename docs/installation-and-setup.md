---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.3

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`.

```sh
go get github.com/spatie/laravel-missing-page-redirector-go@v0.1.3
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

The package registers its global middleware when added to `Packages`. There is no config file to publish.

`Config.Redirects` defaults to no rules, `Config.Redirector` to the configured rules, `Config.StatusCodes` to `[]int{404}`, and `Config.DisableMiddleware` to `false`.

By default the package only redirects 404s. Set `StatusCodes` to a slice of other response codes, or leave the slice empty to redirect regardless of the response code. Use `nil` to disable lookups. You can also set `MISSING_PAGE_REDIRECTOR_STATUS_CODES` to a comma-separated list, `all`, or `disabled`. Callbacks passed to `New` run after the environment settings.

For fallback-only use, set `DisableMiddleware` to true.
