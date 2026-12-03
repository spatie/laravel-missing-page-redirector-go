---
title: Usage
weight: 3
---

Creating a redirect is easy. You just have to add an entry to `Redirects` in the package configuration:

```go
import "github.com/spatie/laravel-missing-page-redirector-go"

func redirects() *redirector.Package {
    return redirector.New(func(c *redirector.Config) {
        c.Redirects = redirector.Rules{
            {From: "/non-existing-page", To: "/existing-page"},
        }
    })
}
```

You may use route parameters like you're used to when using Laravel's routes:

```go
func blogRedirects() *redirector.Package {
    return redirector.New(func(c *redirector.Config) {
        c.Redirects = redirector.Rules{
            {From: "/old-blog/{url}", To: "/new-blog/{url}"},
        }
    })
}
```

Optional parameters are also an option. Use `/old-blog/{url?}` to match the old blog path with or without the final segment.

Finally, you can use an asterisk as a wildcard parameter that will match multiple URL segments:

```go
func wildcardRedirects() *redirector.Package {
    return redirector.New(func(c *redirector.Config) {
        c.Redirects = redirector.Rules{
            {From: "/old-blog/*", To: "/new-blog/{wildcard}"},
        }
    })
}
```

This redirects `/old-blog/foo/bar/baz` to `/new-blog/foo/bar/baz`. Rules are checked in order, and query strings are not copied to the destination.

By default the package only redirects GET and HEAD requests with a `404` response. Set `StatusCodes` to `[]int{418, 500}` to check other response codes, or `[]int{}` to redirect regardless of the response code. Set it to `nil` to disable lookups.

The default redirect status is `301 Moved Permanently`. Set `Status: 302` on a rule to use a temporary redirect instead. Supported statuses are 301, 302, 303, 307 and 308.

Destinations can be root-relative paths or absolute HTTP(S) URLs. Keep rules in trusted application configuration. Invalid static rules fail startup, and redirects that produce unsafe destinations or detected loops leave the original response unchanged. Set Laravel's `APP_URL` correctly for same-origin loop checks.

## Events

The package fires a `redirector.RouteWasHit` event when it finds a redirect for the route. A `redirector.RedirectNotFound` is fired when no usable redirect was found.

## Creating your own redirector

By default this package gets its redirects from `Config.Redirects`. If you want to use another source for your redirects, for example a database, you can create your own redirector.

A valid redirector implements this interface:

```go
import (
    "context"
    "net/http"
)

type Redirector interface {
    GetRedirectsFor(context.Context, *http.Request) (redirector.Rules, error)
}
```

The method returns an ordered slice of old path patterns and new destinations. Set `Config.Redirector` to your implementation. For a short implementation, you can use `redirector.RedirectorFunc`:

```go
func customRedirects() *redirector.Package {
    return redirector.New(func(c *redirector.Config) {
        c.Redirector = redirector.RedirectorFunc(func(ctx context.Context, request *http.Request) (redirector.Rules, error) {
            return redirector.Rules{{From: "/old", To: "/new"}}, nil
        })
    })
}
```

## If you want to use a fallback handler

If you already have fallback logic, set `Config.DisableMiddleware = true` and call the redirector from your handler:

```go
import "go.laravel.com/web"

func fallback(r *web.Request) *web.Response {
    response, err := redirector.From(r).GetRedirectFor(r)
    if err != nil {
        return web.Fail(err)
    }
    if response != nil {
        return response
    }
    return web.Abort(404)
}
```

You can adjust where the redirect lookup happens relative to your other fallback logic.
