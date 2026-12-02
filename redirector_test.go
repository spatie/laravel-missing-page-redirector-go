package redirector_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spatie/laravel-missing-page-redirector-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/existing", func(r *web.Request) *web.Response { return web.Text("existing page").WithHeader("X-Original", "yes") })
			route.Get("/error", func(r *web.Request) *web.Response { return web.Abort(500) })
			route.Get("/missing", func(r *web.Request) *web.Response {
				return web.Text("original missing body").WithStatus(404).WithHeader("X-Original", "yes")
			})
		}},
	}, options...).WithoutRedirects()
}

func TestRedirectRulesThroughApplication(t *testing.T) {
	rules := redirector.Rules{
		{From: "/old", To: "/new"},
		{From: "/path/*", To: "/new-path/{wildcard}"},
		{From: "/segment1/{id}/segment2/{slug}", To: "/segment2/{slug}"},
		{From: "/posts/{id}-{slug}", To: "/articles/{id}/{slug}"},
		{From: "/optional/{one?}/{two?}", To: "/new/{one}/{two}"},
		{From: "temporary", To: "/current?fixed=1#part", Status: 307},
		{From: "/external", To: "https://docs.example.org/guide"},
		{From: "/priority/special", To: "/specific"},
		{From: "/priority/{slug}", To: "/general/{slug}"},
		{From: "/suffix/*/edit", To: "/edit/{wildcard}"},
	}
	client := newApp(t, redirector.New(func(c *redirector.Config) { c.Redirects = rules }))
	for _, test := range []struct {
		path, target string
		status       int
	}{
		{"/old?drop=1&drop=2", "/new", 301},
		{"/old/", "/new", 301},
		{"/path/to/a/page", "/new-path/to/a/page", 301},
		{"/segment1/123/segment2/abc", "/segment2/abc", 301},
		{"/posts/123-some-slug", "/articles/123/some-slug", 301},
		{"/optional", "/new", 301},
		{"/optional/alpha", "/new/alpha", 301},
		{"/optional/alpha/beta", "/new/alpha/beta", 301},
		{"/optional/a%2Fb", "/new/a%2Fb", 301},
		{"/temporary?ignored=1", "/current?fixed=1#part", 307},
		{"/external", "https://docs.example.org/guide", 301},
		{"/priority/special", "/specific", 301},
		{"/suffix/one/two/edit", "/edit/one/two", 301},
	} {
		t.Run(test.path, func(t *testing.T) {
			client.Get(test.path).AssertStatus(test.status).AssertHeader("Location", test.target)
		})
	}
	client.Get("/old/extra").AssertNotFound()
	client.Get("/OLD").AssertNotFound()
	client.Get("/optional/a/b/c").AssertNotFound()
	client.Head("/old").AssertStatus(301).AssertHeader("Location", "/new")
	client.Post("/old", nil).AssertNotFound()
}

func TestResponsePolicyAndOriginalResponse(t *testing.T) {
	for _, test := range []struct {
		name     string
		codes    []int
		env      string
		override bool
		want     int
	}{
		{name: "default", want: 200},
		{name: "all", codes: []int{}, override: true, want: 301},
		{name: "disabled", codes: nil, override: true, want: 200},
		{name: "selected", codes: []int{200, 500}, override: true, want: 301},
		{name: "excluded", codes: []int{418, 403}, override: true, want: 200},
		{name: "environment", env: "200,500", want: 301},
		{name: "environment all", env: "all", want: 301},
		{name: "environment disabled", env: "disabled", want: 200},
		{name: "code wins", env: "all", codes: []int{404}, override: true, want: 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newApp(t, redirector.New(func(c *redirector.Config) {
				c.Redirects = redirector.Rules{{From: "/existing", To: "/new"}, {From: "/error", To: "/new"}}
				if test.override {
					c.StatusCodes = test.codes
				}
			}), laraveltest.Env(map[string]string{"MISSING_PAGE_REDIRECTOR_STATUS_CODES": test.env}))
			dispatched := eventtest.New(client)
			response := client.Get("/existing").AssertStatus(test.want)
			if test.want == 200 {
				response.AssertSee("existing page").AssertHeader("X-Original", "yes")
			} else {
				response.AssertHeader("Location", "/new")
			}
			if test.want == 200 {
				dispatched.AssertNothingDispatched()
			}
			if test.want == 301 {
				client.Get("/error").AssertStatus(301).AssertHeader("Location", "/new")
				client.Post("/old", nil).AssertNotFound()
			}
		})
	}
	client := newApp(t, redirector.New())
	client.Get("/missing").AssertStatus(404).AssertSee("original missing body").AssertHeader("X-Original", "yes")
	client.Get("/error").AssertStatus(500)
}

func TestEventsDescribeHitAndMiss(t *testing.T) {
	client := newApp(t, redirector.New(func(c *redirector.Config) {
		c.Redirects = redirector.Rules{{From: "/old/{slug}", To: "/new/{slug}", Status: 302}}
	}))
	dispatched := eventtest.New(client)
	client.Get("/old/title").AssertStatus(302)
	dispatched.AssertDispatched(func(e redirector.RouteWasHit) bool {
		return e.Route == "/new/title" && e.MissingURL == "/old/{slug}" && e.StatusCode == 302
	})
	client.Get("/unmapped?q=one&q=two").AssertNotFound()
	dispatched.AssertDispatched(func(e redirector.RedirectNotFound) bool {
		return e.Request.Path == "/unmapped" && e.Request.Query == "q=one&q=two"
	})
}

func TestCustomRedirectorReadsCurrentRequestAndData(t *testing.T) {
	destination := "/first"
	provider := redirector.RedirectorFunc(func(ctx context.Context, r *http.Request) (redirector.Rules, error) {
		if r.Header.Get("X-Legacy-Site") != "yes" {
			return nil, nil
		}
		if redirector.From(ctx) == nil {
			return nil, errors.New("missing application context")
		}
		return redirector.Rules{{From: r.URL.Path, To: destination}}, nil
	})
	client := newApp(t, redirector.New(func(c *redirector.Config) {
		c.Redirector = provider
		c.Redirects = redirector.Rules{{From: "/old", To: "unused-invalid-static-target"}}
	}))
	client.Get("/old").AssertNotFound()
	client.WithHeader("X-Legacy-Site", "yes").Get("/old").AssertHeader("Location", "/first")
	destination = "/second"
	client.WithHeader("X-Legacy-Site", "yes").Get("/old").AssertHeader("Location", "/second")
}

func TestProviderAndListenerFailuresAreNotMisses(t *testing.T) {
	failure := errors.New("storage unavailable")
	client := newApp(t, redirector.New(func(c *redirector.Config) {
		c.Redirector = redirector.RedirectorFunc(func(context.Context, *http.Request) (redirector.Rules, error) { return nil, failure })
	}))
	dispatched := eventtest.New(client)
	client.Get("/old").AssertStatus(500)
	dispatched.AssertNothingDispatched()
	listenerClient := laraveltest.New(t, laravel.Options{
		Packages:  []laravel.Package{redirector.New(func(c *redirector.Config) { c.Redirects = redirector.Rules{{From: "/old", To: "/new"}} })},
		Listeners: []laravel.Listener{laravel.Listen(func(context.Context, redirector.RouteWasHit) error { return failure })},
	})
	listenerClient.Get("/old").AssertStatus(500)
}

func TestFallbackAndCancellation(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{redirector.New(func(c *redirector.Config) {
			c.DisableMiddleware = true
			c.Redirects = redirector.Rules{{From: "/old", To: "/new"}}
		})},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/{slug}", func(r *web.Request) *web.Response {
				res, err := redirector.From(r).GetRedirectFor(r)
				if err != nil {
					return web.Fail(err)
				}
				if res != nil {
					return res
				}
				return web.Text("custom fallback").WithStatus(404)
			})
		}},
	})
	client.WithoutRedirects().Get("/old").AssertStatus(301).AssertHeader("Location", "/new")
	client.Get("/unmapped").AssertStatus(404).AssertSee("custom fallback")
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	r := httptest.NewRequest("GET", "/old", nil).WithContext(ctx)
	_, err := redirector.From(client.Context()).GetRedirectFor(&web.Request{Request: r})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
}

func TestLoopsAndUnsafeSubstitutionLeaveOriginalResponse(t *testing.T) {
	client := newApp(t, redirector.New(func(c *redirector.Config) {
		c.Redirects = redirector.Rules{
			{From: "/self", To: "/self#fragment"},
			{From: "/a", To: "/b"}, {From: "/b", To: "/a"},
			{From: "/grow/*", To: "/grow/again/{wildcard}"},
			{From: "/unsafe/*", To: "/{wildcard}"},
			{From: "/valid", To: "/final"},
		}
	}))
	for _, path := range []string{"/self", "/a", "/grow/start", "/unsafe//evil.example"} {
		client.Get(path).AssertNotFound()
	}
	client.Get("/valid").AssertStatus(301).AssertHeader("Location", "/final")
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	for _, rule := range []redirector.Rule{
		{From: "/{bad", To: "/new"},
		{From: "/{id}/{id}", To: "/new"},
		{From: "/{id?}/fixed", To: "/new"},
		{From: "/old", To: "javascript:alert(1)"},
		{From: "/old", To: "//evil.example"},
		{From: "/old", To: "/new\r\nX-Injected: yes"},
		{From: "/{host}", To: "https://{host}/path"},
		{From: "/{host}", To: "HTTPS://{host}/path"},
		{From: "/old", To: "/new", Status: 200},
	} {
		app, err := laravel.New(laravel.Options{Packages: []laravel.Package{redirector.New(func(c *redirector.Config) { c.Redirects = redirector.Rules{rule} })}})
		if err == nil {
			t.Fatalf("accepted invalid rule %+v, app %v", rule, app)
		}
		if !strings.Contains(err.Error(), "redirector:") {
			t.Fatalf("startup failed for an unrelated reason: %v", err)
		}
	}
}

func TestPackageReuseDoesNotShareApplicationRules(t *testing.T) {
	pkg := redirector.New(func(c *redirector.Config) { c.Redirects = redirector.Rules{{From: "/old", To: "/new"}} })
	first := newApp(t, pkg)
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"MISSING_PAGE_REDIRECTOR_STATUS_CODES": "disabled"}))
	first.Get("/old").AssertStatus(301)
	second.Get("/old").AssertNotFound()
}

func ExampleNew() {
	pkg := redirector.New(func(c *redirector.Config) {
		c.Redirects = redirector.Rules{{From: "/old-blog/{slug}", To: "/blog/{slug}"}}
	})
	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_ENV": "testing"}),
		Packages: []laravel.Package{pkg},
	})
	if err != nil {
		panic(err)
	}
	defer app.Close()
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", "/old-blog/hello", nil))
	fmt.Println(response.Code, response.Header().Get("Location"))
	// Output: 301 /blog/hello
}
