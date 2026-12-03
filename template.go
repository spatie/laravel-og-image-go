package ogimage

import (
	"crypto/md5"
	"fmt"
	"html"
	"html/template"
	"io"
	"regexp"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

// Options override a template's format or dimensions. Set both dimensions or neither.
type Options struct {
	Width, Height int
	Format        string
}

func (o Options) validate() error {
	if (o.Width == 0) != (o.Height == 0) || o.Width < 0 || o.Height < 0 || o.Width > 8192 || o.Height > 8192 {
		return fmt.Errorf("ogimage: width and height must both be between 1 and 8192, or both omitted")
	}
	if o.Format != "" && o.Format != "jpeg" && o.Format != "jpg" && o.Format != "png" && o.Format != "webp" {
		return fmt.Errorf("ogimage: unsupported format %q", o.Format)
	}
	return nil
}

// HTML wraps already-rendered, trusted application HTML in an inert template.
// Escape untrusted text before passing it. The output is never compiled again.
func HTML(content string, options ...Options) (template.HTML, error) {
	if len(options) > 1 {
		return "", fmt.Errorf("ogimage: expected at most one Options value")
	}
	var o Options
	if len(options) == 1 {
		o = options[0]
	}
	if err := o.validate(); err != nil {
		return "", err
	}
	attrs := ""
	if o.Format != "" {
		attrs += ` data-og-format="` + o.Format + `"`
	}
	if o.Width != 0 {
		attrs += fmt.Sprintf(` data-og-width="%d" data-og-height="%d"`, o.Width, o.Height)
	}
	return template.HTML(`<template data-og-image` + attrs + `>` + content + `</template>`), nil
}

// ImageURL uses an existing image without generating or caching a screenshot.
func ImageURL(value string) (template.HTML, error) {
	if err := httpURL(value); err != nil {
		return "", err
	}
	return template.HTML(`<template data-og-image data-og-url="` + html.EscapeString(value) + `"></template>`), nil
}

// Hash matches the PHP content hash, including dimensions only when overridden.
// It identifies content, not authentication or authorization.
func Hash(content string, options Options) string {
	if options.Width != 0 && options.Height != 0 {
		content += fmt.Sprintf("-%dx%d", options.Width, options.Height)
	}
	return fmt.Sprintf("%x", md5.Sum([]byte(content)))
}

type extracted struct {
	content   string
	options   Options
	directURL string
}

func extract(source string) (*extracted, error) {
	z := xhtml.NewTokenizer(strings.NewReader(source))
	offset, start, depth := 0, 0, 0
	var result *extracted
	for {
		kind := z.Next()
		raw := z.Raw()
		before := offset
		offset += len(raw)
		if kind == xhtml.ErrorToken {
			if z.Err() != io.EOF {
				return nil, z.Err()
			}
			return nil, nil
		}
		if kind == xhtml.StartTagToken {
			token := z.Token()
			if token.Data != "template" {
				continue
			}
			if result != nil {
				depth++
				continue
			}
			attrs := map[string]string{}
			for _, a := range token.Attr {
				attrs[a.Key] = a.Val
			}
			if _, ok := attrs["data-og-image"]; !ok {
				continue
			}
			result = &extracted{directURL: attrs["data-og-url"], options: Options{Format: attrs["data-og-format"]}}
			for name, target := range map[string]*int{"data-og-width": &result.options.Width, "data-og-height": &result.options.Height} {
				if value, ok := attrs[name]; ok {
					n, err := strconv.Atoi(value)
					if err != nil || n <= 0 {
						return nil, fmt.Errorf("ogimage: invalid %s", name)
					}
					*target = n
				}
			}
			if err := result.options.validate(); err != nil {
				return nil, err
			}
			start, depth = offset, 1
		}
		if kind == xhtml.EndTagToken && result != nil {
			token := z.Token()
			if token.Data == "template" {
				depth--
				if depth == 0 {
					result.content = source[start:before]
					return result, nil
				}
			}
		}
	}
}

var headPattern = regexp.MustCompile(`(?is)<head\b[^>]*>(.*?)</head\s*>`)
var headClose = regexp.MustCompile(`(?i)</head\s*>`)
var bodyClose = regexp.MustCompile(`(?i)</body\s*>`)

func insertBefore(source string, pattern *regexp.Regexp, value string) (string, bool) {
	loc := pattern.FindStringIndex(source)
	if loc == nil {
		return source, false
	}
	return source[:loc[0]] + value + "\n" + source[loc[0]:], true
}

func metaTags(value string) string {
	u := html.EscapeString(value)
	return `<meta property="og:image" content="` + u + `">` + "\n" + `<meta name="twitter:image" content="` + u + `">` + "\n" + `<meta name="twitter:card" content="summary_large_image">`
}
