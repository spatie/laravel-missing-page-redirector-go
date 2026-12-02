// Package redirector redirects missing pages in Laravel Go applications.
package redirector

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/event"
	"go.laravel.com/web"
)

// Redirector supplies ordered rules for each eligible request. Implementations
// may query a database using ctx and must support concurrent requests.
type Redirector interface {
	GetRedirectsFor(ctx context.Context, request *http.Request) (Rules, error)
}

// RedirectorFunc adapts a function to Redirector.
type RedirectorFunc func(context.Context, *http.Request) (Rules, error)

func (f RedirectorFunc) GetRedirectsFor(ctx context.Context, request *http.Request) (Rules, error) {
	return f(ctx, request)
}

// Config controls the redirect source and response policy.
type Config struct {
	Redirects  Rules
	Redirector Redirector
	// StatusCodes defaults to [404]. An empty non-nil slice allows every
	// response status. A nil slice disables lookups, including fallback use.
	StatusCodes []int
	// DisableMiddleware leaves the service available for explicit fallback use.
	DisableMiddleware bool
}

// Package installs the service and global middleware.
type Package struct{ configure []func(*Config) }

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register builds app-scoped rules, applying callbacks after environment defaults.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{StatusCodes: []int{http.StatusNotFound}}
	value := app.Env().String("MISSING_PAGE_REDIRECTOR_STATUS_CODES", "404")
	switch value {
	case "all":
		cfg.StatusCodes = []int{}
	case "disabled":
		cfg.StatusCodes = nil
	default:
		cfg.StatusCodes = nil
		for _, part := range strings.Split(value, ",") {
			code, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || code < 100 || code > 599 {
				return fmt.Errorf("redirector: invalid response status %q", part)
			}
			cfg.StatusCodes = append(cfg.StatusCodes, code)
		}
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	for _, code := range cfg.StatusCodes {
		if code < 100 || code > 599 {
			return fmt.Errorf("redirector: invalid response status %d", code)
		}
	}
	var rules []compiledRule
	if cfg.Redirector == nil {
		var err error
		rules, err = compileRules(cfg.Redirects)
		if err != nil {
			return err
		}
	}
	origin, err := url.Parse(app.Config().App.URL)
	if err != nil {
		return fmt.Errorf("redirector: application URL: %w", err)
	}
	service := &Service{rules: rules, provider: cfg.Redirector, statusCodes: slices.Clone(cfg.StatusCodes), origin: origin}
	app.Services(service)
	if !cfg.DisableMiddleware {
		app.Middleware(func(m *laravel.Middleware) { m.Global.Append(RedirectsMissingPages{}) })
	}
	return nil
}

// Service resolves redirects without dispatching speculative HTTP requests.
type Service struct {
	rules       []compiledRule
	provider    Redirector
	statusCodes []int
	origin      *url.URL
}

func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// RedirectsMissingPages runs after the application has produced its response.
type RedirectsMissingPages struct{}

func (RedirectsMissingPages) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	service := From(r)
	status := response.Status
	if status == 0 {
		status = http.StatusOK
	}
	if service.statusCodes == nil || (len(service.statusCodes) != 0 && !slices.Contains(service.statusCodes, status)) {
		return response
	}
	redirect, err := service.GetRedirectFor(r)
	if err != nil {
		return web.Fail(err)
	}
	if redirect != nil {
		return redirect
	}
	return response
}

// RouteWasHit is dispatched before returning a redirect.
type RouteWasHit struct {
	Route      string
	MissingURL string
	StatusCode int
}

// RedirectNotFound is dispatched after an eligible lookup with no usable rule.
// Request contains the encoded path and raw query, not headers or a live body.
type RedirectNotFound struct{ Request RedirectRequest }

type RedirectRequest struct {
	Path  string
	Query string
}

// GetRedirectFor supports fallback handlers. It ignores the response-status
// filter, but respects disabled lookups and only handles GET and HEAD.
// A miss returns (nil, nil). Provider and listener failures return an error.
func (s *Service) GetRedirectFor(r *web.Request) (*web.Response, error) {
	if s.statusCodes == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return nil, nil
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	rules := s.rules
	if s.provider != nil {
		provided, err := s.provider.GetRedirectsFor(r, r.Request)
		if err != nil {
			return nil, fmt.Errorf("redirector: load rules: %w", err)
		}
		rules, err = compileRules(provided)
		if err != nil {
			return nil, err
		}
	}
	path := r.URL.EscapedPath()
	location, status, source, found := resolve(rules, path)
	if !found || hasLoop(rules, s.origin, path, r.URL.RawQuery) {
		err := event.Dispatch(r, RedirectNotFound{Request: RedirectRequest{Path: path, Query: r.URL.RawQuery}})
		return nil, err
	}
	if err := event.Dispatch(r, RouteWasHit{Route: location, MissingURL: source, StatusCode: status}); err != nil {
		return nil, err
	}
	return web.Redirect(location).WithStatus(status), nil
}

var _ laravel.Package = (*Package)(nil)
