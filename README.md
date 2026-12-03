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

Creating a redirect is easy. You just have to add an entry to `Redirects` in the callback passed to `redirector.New`:

```go
func redirects() *redirector.Package {
    return redirector.New(func(c *redirector.Config) {
        c.Redirects = redirector.Rules{
            {From: "/non-existing-page", To: "/existing-page"},
            {From: "/old-blog/{url}", To: "/new-blog/{url}"},
            {From: "/archive/{year?}/{month?}", To: "/articles/{year}/{month}"},
            {From: "/old-path/*", To: "/new-path/{wildcard}"},
            {From: "/temporary", To: "/current", Status: 302},
        }
    })
}
```

You may use route parameters like you're used to when using Laravel's routes. Optional parameters are also an option. An asterisk matches multiple URL segments, available as `{wildcard}` in the destination.

By default the package only redirects GET and HEAD requests with a `404` response. Set `StatusCodes` to a slice of other response codes, or an empty slice to redirect regardless of the response code. Set it to `nil` to disable lookups.

The default redirect status is `301 Moved Permanently`. You can override it with the rule's `Status` field, as shown above.

Rules are checked in order. Destinations must be root-relative paths or absolute HTTP(S) URLs. Keep rules in trusted application configuration. Unsafe destinations and detected loops leave the original response unchanged. Set `APP_URL` correctly for same-origin loop checks.

## Events

The package fires a `redirector.RouteWasHit` event when it finds a redirect for the route. A `redirector.RedirectNotFound` is fired when no usable redirect was found.

## Creating your own redirector

Set `c.Redirector` to an implementation of this interface:

```go
type Redirector interface {
    GetRedirectsFor(ctx context.Context, request *http.Request) (redirector.Rules, error)
}
```

The method returns an ordered slice of old path patterns and new destinations. `redirector.RedirectorFunc` adapts a function with this signature.

## If you want to use a fallback handler

Set `c.DisableMiddleware = true`, then call the service in your fallback handler:

```go
func fallback(r *web.Request) *web.Response {
    res, err := redirector.From(r).GetRedirectFor(r)
    if err != nil {
        return web.Fail(err)
    }
    if res != nil {
        return res
    }
    return web.Abort(404)
}
```

Import `go.laravel.com/web`. You can adjust where lookup happens relative to your other fallback logic.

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
