package ogimage

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

// ErrNotFound means the filename is invalid or its page metadata is absent.
var ErrNotFound = errors.New("ogimage: image metadata not found")

// Service is immutable after registration and safe for concurrent requests.
type Service struct{ config Config }

// Metadata is cached for Config.MetadataTTL unless cleared or evicted earlier.
type Metadata struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Prepare injects social tags and caches the page URL, or renders preview HTML.
// Only pass successful HTML page responses, never JSON, files or streams.
func (s *Service) Prepare(r *web.Request, source string) (string, error) {
	x, err := extract(source)
	if err != nil {
		return "", err
	}
	if x == nil {
		if inject := s.config.Actions.InjectFallback; inject != nil {
			source, err = inject(r, s, source)
		} else {
			source, err = s.DefaultInjectFallback(r, source)
		}
		if err != nil {
			return "", err
		}
		x, err = extract(source)
		if err != nil {
			return "", err
		}
	}
	if x == nil {
		return source, nil
	}
	if x.directURL != "" {
		if err := httpURL(x.directURL); err != nil {
			return "", err
		}
		result, _ := insertBefore(source, headClose, metaTags(x.directURL))
		return result, nil
	}
	pageURL, err := s.resolveURL(r)
	if err != nil {
		return "", err
	}
	hash := Hash(x.content, x.options)
	if err := s.StoreMetadata(r, hash, Metadata{URL: pageURL, Width: x.options.Width, Height: x.options.Height}); err != nil {
		return "", err
	}
	if r.URL.Query().Has(s.config.PreviewParameter) {
		if render := s.config.Actions.RenderScreenshot; render != nil {
			return render(r, s, source)
		}
		return s.DefaultRenderScreenshot(r, source)
	}
	format := s.config.Format
	if x.options.Format != "" {
		format = x.options.Format
	}
	result, _ := insertBefore(source, headClose, metaTags(s.URL(hash, format)))
	return result, nil
}

func (s *Service) resolveURL(r *web.Request) (string, error) {
	if s.config.ResolveURL != nil {
		u, err := s.config.ResolveURL(r)
		if err != nil {
			return "", err
		}
		return u, httpURL(u)
	}
	base, _ := url.Parse(s.config.BaseURL)
	path := strings.TrimRight(base.EscapedPath(), "/") + r.URL.EscapedPath()
	base.Path, _ = url.PathUnescape(path)
	base.RawPath = path
	base.RawQuery, base.Fragment = "", ""
	base.ForceQuery = false
	return base.String(), nil
}

// URL returns the stable application endpoint, not a storage URL.
func (s *Service) URL(hash, format string) string {
	return strings.TrimRight(s.config.BaseURL, "/") + "/og-image/" + hash + "." + format
}

// StoreMetadata remembers the first page for content, without replacing earlier metadata.
func (s *Service) StoreMetadata(ctx context.Context, hash string, metadata Metadata) error {
	if !hashPattern.MatchString(hash) {
		return ErrNotFound
	}
	if err := httpURL(metadata.URL); err != nil {
		return err
	}
	if err := (Options{Width: metadata.Width, Height: metadata.Height}).validate(); err != nil {
		return err
	}
	_, err := cache.Add(ctx, "og-image:"+hash, metadata, s.config.MetadataTTL)
	return err
}

// Metadata retrieves the page URL and optional per-template dimensions.
func (s *Service) Metadata(ctx context.Context, hash string) (Metadata, bool, error) {
	if !hashPattern.MatchString(hash) {
		return Metadata{}, false, ErrNotFound
	}
	return cache.Get[Metadata](ctx, "og-image:"+hash)
}

// DefaultInjectFallback adds a fallback template only when a body closing tag exists.
func (s *Service) DefaultInjectFallback(r *web.Request, source string) (string, error) {
	if s.config.Fallback == nil {
		return source, nil
	}
	content, err := s.config.Fallback(r)
	if err != nil || content == "" {
		return source, err
	}
	wrapped, err := HTML(content)
	if err != nil {
		return "", err
	}
	result, _ := insertBefore(source, bodyClose, string(wrapped))
	return result, nil
}

// ScreenshotLayout is passed to the overridable og-image::screenshot view.
type ScreenshotLayout struct {
	Head, Content template.HTML
	Width, Height int
}

// DefaultRenderScreenshot preserves the page's head and renders only template content.
func (s *Service) DefaultRenderScreenshot(ctx context.Context, source string) (string, error) {
	x, err := extract(source)
	if err != nil || x == nil {
		return source, err
	}
	w, h := s.config.Width, s.config.Height
	if x.options.Width != 0 {
		w, h = x.options.Width, x.options.Height
	}
	head := ""
	if match := headPattern.FindStringSubmatch(source); match != nil {
		head = match[1]
	}
	body, err := view.Render(ctx, "og-image::screenshot", ScreenshotLayout{Head: template.HTML(head), Content: template.HTML(x.content), Width: w, Height: h})
	return string(body), err
}

var hashPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)
var filenamePattern = regexp.MustCompile(`^([a-f0-9]{32})\.(jpeg|jpg|png|webp)$`)

// Response serves a validated filename using the configured generation action.
func (s *Service) Response(r *web.Request) *web.Response {
	filename := r.PathValue("filename")
	if !filenamePattern.MatchString(filename) {
		return web.Abort(http.StatusNotFound)
	}
	if action := s.config.Actions.Generate; action != nil {
		return action(r, s, filename)
	}
	return s.DefaultResponse(r, filename)
}

// DefaultResponse generates missing images under a shared cache lock and serves them.
func (s *Service) DefaultResponse(r *web.Request, filename string) *web.Response {
	parts := filenamePattern.FindStringSubmatch(filename)
	if parts == nil {
		return web.Abort(http.StatusNotFound)
	}
	path := s.config.Path + "/" + filename
	if err := s.Generate(r, filename); err != nil {
		if errors.Is(err, ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	disk := storage.Use(s.config.Disk)
	var response *web.Response
	if s.config.RemoteDisk {
		u, err := disk.URL(r, path)
		if err != nil {
			return web.Fail(err)
		}
		response = web.Redirect(u).WithStatus(http.StatusMovedPermanently)
	} else {
		response = web.DiskFile(storage.From(r).Disk(s.config.Disk), path)
		mime := "image/jpeg"
		if parts[2] == "png" {
			mime = "image/png"
		}
		if parts[2] == "webp" {
			mime = "image/webp"
		}
		response.WithHeader("Content-Type", mime)
	}
	if s.config.MaxAge > 0 {
		response.WithHeader("Cache-Control", fmt.Sprintf("public, max-age=%d", int64(s.config.MaxAge.Seconds())))
	} else {
		response.WithHeader("Cache-Control", "no-store")
	}
	return response.WithHeader("X-Content-Type-Options", "nosniff")
}

// Generate captures a known image once. Unknown names never trigger browser navigation.
func (s *Service) Generate(ctx context.Context, filename string) error {
	parts := filenamePattern.FindStringSubmatch(filename)
	if parts == nil {
		return ErrNotFound
	}
	disk := storage.Use(s.config.Disk)
	path := s.config.Path + "/" + filename
	exists, err := disk.Exists(ctx, path)
	if err != nil || exists {
		return err
	}
	metadata, ok, err := s.Metadata(ctx, parts[1])
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return cache.Lock(ctx, "og-image-generate:"+Hash(metadata.URL, Options{}), s.config.LockTimeout).BlockRun(ctx, s.config.LockTimeout, func(ctx context.Context) error {
		exists, err := disk.Exists(ctx, path)
		if err != nil || exists {
			return err
		}
		u, err := url.Parse(metadata.URL)
		if err != nil {
			return err
		}
		query := u.Query()
		query.Set(s.config.PreviewParameter, "")
		u.RawQuery = query.Encode()
		w, h := s.config.Width, s.config.Height
		if metadata.Width != 0 {
			w, h = metadata.Width, metadata.Height
		}
		shot := Screenshot{URL: u.String(), Width: w, Height: h, Format: parts[2], Quality: s.config.Quality, Scale: 2}
		if s.config.ConfigureScreenshot != nil {
			s.config.ConfigureScreenshot(&shot)
		}
		if err := shot.validate(); err != nil {
			return err
		}
		bytes, err := s.config.Driver.Capture(ctx, shot)
		if err != nil {
			return fmt.Errorf("ogimage: screenshot failed: %w", err)
		}
		return disk.Put(ctx, path, bytes)
	})
}

// GenerateForURL fetches a trusted page and pre-generates its image.
// Never pass arbitrary visitor input. Fetching pages and browser navigation can reach private networks.
func (s *Service) GenerateForURL(ctx context.Context, pageURL string, format ...string) (string, error) {
	if err := httpURL(pageURL); err != nil {
		return "", err
	}
	if len(format) > 1 {
		return "", fmt.Errorf("ogimage: expected at most one format")
	}
	response, err := httpclient.EnsureSuccessful().Get(ctx, pageURL)
	if err != nil {
		return "", err
	}
	x, err := extract(response.Text())
	if err != nil {
		return "", err
	}
	if x == nil {
		return "", fmt.Errorf("ogimage: no OG image template found")
	}
	if x.directURL != "" {
		return x.directURL, httpURL(x.directURL)
	}
	f := s.config.Format
	if x.options.Format != "" {
		f = x.options.Format
	}
	if len(format) == 1 {
		f = format[0]
	}
	if err := (Options{Format: f}).validate(); err != nil {
		return "", err
	}
	hash := Hash(x.content, x.options)
	if err := s.StoreMetadata(ctx, hash, Metadata{URL: response.URL.String(), Width: x.options.Width, Height: x.options.Height}); err != nil {
		return "", err
	}
	filename := hash + "." + f
	if err := s.Generate(ctx, filename); err != nil {
		return "", err
	}
	return storage.Use(s.config.Disk).URL(ctx, s.config.Path+"/"+filename)
}

// Render processes successful buffered HTML web responses, leaving streams and JSON untouched.
type Render struct{}

func (Render) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if response.Status >= 300 || response.Body == nil || response.Header.Get("Content-Encoding") != "" || !strings.HasPrefix(strings.ToLower(response.Header.Get("Content-Type")), "text/html") {
		return response
	}
	output, err := From(r).Prepare(r, string(response.Body))
	if err != nil {
		return web.Fail(err)
	}
	if output != string(response.Body) {
		response.Body = []byte(output)
		response.Header.Del("Content-Length")
		response.Header.Del("ETag")
		response.Header.Del("Last-Modified")
	}
	return response
}
