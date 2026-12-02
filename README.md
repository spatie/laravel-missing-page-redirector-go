# Redirect missing pages in your Laravel Go application

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-missing-page-redirector-go?style=flat-square)](https://github.com/spatie/laravel-missing-page-redirector-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-missing-page-redirector-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-missing-page-redirector-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-missing-page-redirector-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-missing-page-redirector-go)

When transitioning from an old site to a new one your URLs may change. If your old site was popular you probably want to retain your SEO worth. One way of doing this is by providing [permanent redirects from your old URLs to your new URLs](https://support.google.com/webmasters/answer/93633?hl=en). This package makes that process easy.

Add your redirects to the package configuration. Want to use the database as your source of redirects? [Create your own redirector](#creating-your-own-redirector).

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-missing-page-redirector-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-missing-page-redirector-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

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

The package registers its global middleware automatically. There is no config file to publish.

## Usage

```go
c.Redirects = redirector.Rules{
    {From: "/non-existing-page", To: "/existing-page"},
    {From: "/old-blog/{slug}", To: "/blog/{slug}"},
    {From: "/archive/{year?}/{month?}", To: "/articles/{year}/{month}"},
    {From: "/old-path/*", To: "/new-path/{wildcard}"},
    {From: "/temporary", To: "/current", Status: 302},
}
```

Rules are ordered, and the first match wins. Named parameters match one segment. Optional parameters must be trailing segments. A wildcard matches multiple segments. Missing optional target segments are removed. The default redirect status is 301.

By default only 404 responses to GET or HEAD requests are eligible. Set `c.StatusCodes = []int{418, 500}` to select other responses, `[]int{}` to allow all response codes, or `nil` to disable lookups. You can also set `MISSING_PAGE_REDIRECTOR_STATUS_CODES` to a comma-separated list, `all`, or `disabled`. Code callbacks override environment defaults.

## Events

The package dispatches native `redirector.RouteWasHit` and `redirector.RedirectNotFound` events. Register listeners using `laravel.Listen`. Provider and listener errors reach the framework's error handler rather than becoming missing redirects.

## Creating your own redirector

Set `c.Redirector` to an implementation of this interface:

```go
type Redirector interface {
    GetRedirectsFor(ctx context.Context, request *http.Request) (redirector.Rules, error)
}
```

`redirector.RedirectorFunc` adapts a function. The package calls it after each eligible response, with the application's context and original HTTP request. Read current database rules there instead of taking a startup snapshot. The custom source replaces `c.Redirects` entirely.

## If you want to use a fallback handler

Set `c.DisableMiddleware = true`, then call the service in your fallback handler:

```go
res, err := redirector.From(r).GetRedirectFor(r)
if err != nil {
    return web.Fail(err)
}
if res != nil {
    return res
}
return web.Abort(404)
```

This method ignores the response-status filter, but still respects disabled lookups and only handles GET and HEAD. You choose whether lookup happens before or after your other fallback logic.

## Differences from PHP

Go registration replaces Composer discovery and published config. Rules use a slice rather than an associative array to preserve precedence. Paths remain percent-encoded, matching is case-sensitive, and incoming queries are discarded. Target queries, fragments and trailing slashes are preserved exactly. Targets must be root-relative paths or absolute HTTP(S) URLs. External URLs in trusted administrator configuration are allowed, as in PHP.

For safety, request captures cannot change a destination's host. Invalid configuration fails startup. Unsafe substituted targets and loops within the returned rule set leave the original response unchanged. Loop checks inspect at most 32 same-origin hops using `APP_URL`, without making HTTP requests. Chains longer than that and nonterminating wildcard expansions are suppressed. Cycles across external sites or different request-dependent rule sets cannot be detected. Unlike PHP's broad exception catch, provider and listener failures are returned explicitly.

See the [documentation](https://spatie.be/docs/laravel-missing-page-redirector-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-missing-page-redirector-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
