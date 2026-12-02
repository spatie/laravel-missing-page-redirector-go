package redirector

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// Rule maps a path pattern to a destination. Status zero means 301.
type Rule struct {
	From   string
	To     string
	Status int
}

// Rules preserves precedence. The first matching rule wins.
type Rules []Rule

type compiledRule struct {
	Rule
	pattern *regexp.Regexp
}

var parameter = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9_]*)(\?)?\}|\*`)
var unresolved = regexp.MustCompile(`/\{[\w-]+\}`)

func compileRules(rules Rules) ([]compiledRule, error) {
	result := make([]compiledRule, 0, len(rules))
	for _, rule := range rules {
		if rule.Status == 0 {
			rule.Status = 301
		}
		switch rule.Status {
		case 301, 302, 303, 307, 308:
		default:
			return nil, fmt.Errorf("redirector: invalid redirect status %d", rule.Status)
		}
		source := "/" + strings.Trim(rule.From, "/")
		var expression strings.Builder
		expression.WriteString("^")
		last, optional := 0, 0
		names := map[string]bool{}
		for _, match := range parameter.FindAllStringSubmatchIndex(source, -1) {
			start, end := match[0], match[1]
			name, capture := "wildcard", ".*"
			if source[start:end] != "*" {
				name, capture = source[match[2]:match[3]], "[^/]+?"
			}
			if names[name] {
				return nil, fmt.Errorf("redirector: duplicate parameter %q", name)
			}
			names[name] = true
			isOptional := match[4] != -1
			if isOptional {
				if start == 0 || source[start-1] != '/' || start-1 < last || (end < len(source) && source[end] != '/') {
					return nil, fmt.Errorf("redirector: optional parameters must be trailing segments in %q", rule.From)
				}
				expression.WriteString(regexp.QuoteMeta(source[last : start-1]))
				expression.WriteString("(?:/")
				optional++
			} else {
				if optional > 0 {
					return nil, fmt.Errorf("redirector: required parameter after optional parameter in %q", rule.From)
				}
				expression.WriteString(regexp.QuoteMeta(source[last:start]))
			}
			expression.WriteString("(?P<" + name + ">" + capture + ")")
			last = end
		}
		if optional > 0 && last != len(source) {
			return nil, fmt.Errorf("redirector: optional parameters must be trailing in %q", rule.From)
		}
		expression.WriteString(regexp.QuoteMeta(source[last:]))
		expression.WriteString(strings.Repeat(")?", optional))
		expression.WriteString("/?$")
		literal := parameter.ReplaceAllString(source, "")
		if strings.ContainsAny(literal, "{}?#\\") {
			return nil, fmt.Errorf("redirector: invalid source %q", rule.From)
		}
		pattern, err := regexp.Compile(expression.String())
		if err != nil {
			return nil, fmt.Errorf("redirector: source %q: %w", rule.From, err)
		}
		sample := parameter.ReplaceAllString(rule.To, "value")
		if strings.ContainsAny(sample, "{}") || !safeTarget(sample) {
			return nil, fmt.Errorf("redirector: invalid destination %q", rule.To)
		}
		if !strings.HasPrefix(rule.To, "/") {
			authority := strings.SplitN(rule.To, "://", 2)[1]
			if i := strings.IndexAny(authority, "/?#"); i >= 0 {
				authority = authority[:i]
			}
			if strings.ContainsAny(authority, "{}*") {
				return nil, fmt.Errorf("redirector: parameters cannot change destination host")
			}
		}
		result = append(result, compiledRule{Rule: rule, pattern: pattern})
	}
	return result, nil
}

func resolve(rules []compiledRule, path string) (string, int, string, bool) {
	for _, rule := range rules {
		matches := rule.pattern.FindStringSubmatch(path)
		if matches == nil {
			continue
		}
		values := map[string]string{}
		for i, name := range rule.pattern.SubexpNames() {
			if i > 0 {
				values[name] = matches[i]
			}
		}
		target := parameter.ReplaceAllStringFunc(rule.To, func(token string) string {
			name := strings.Trim(token, "{}")
			if value, ok := values[name]; ok && value != "" {
				return value
			}
			return token
		})
		target = unresolved.ReplaceAllString(target, "")
		if !safeTarget(target) {
			return "", 0, "", false
		}
		return target, rule.Status, rule.From, true
	}
	return "", 0, "", false
}

func safeTarget(target string) bool {
	if target == "" || len(target) > 8192 || strings.HasPrefix(target, "//") {
		return false
	}
	for _, c := range []byte(target) {
		if c <= ' ' || c >= 127 || c == '\\' || c == '{' || c == '}' {
			return false
		}
	}
	u, err := url.Parse(target)
	if err != nil || u.User != nil {
		return false
	}
	return (strings.HasPrefix(target, "/") && u.Host == "") || ((u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "")
}

func hasLoop(rules []compiledRule, origin *url.URL, requestPath, query string) bool {
	current := *origin
	u, _ := url.Parse(requestPath)
	current.Path, current.RawPath, current.RawQuery = u.Path, u.RawPath, query
	seen := map[string]bool{}
	for range 32 {
		current.Fragment, current.RawFragment = "", ""
		current.Path = path.Clean(current.Path)
		key := current.String()
		if seen[key] {
			return true
		}
		seen[key] = true
		target, _, _, ok := resolve(rules, current.EscapedPath())
		if !ok {
			return false
		}
		next, err := url.Parse(target)
		if err != nil {
			return true
		}
		current = *current.ResolveReference(next)
		if !strings.EqualFold(current.Host, origin.Host) || !strings.EqualFold(current.Scheme, origin.Scheme) {
			return false
		}
	}
	return true
}
