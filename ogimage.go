// Package ogimage generates Open Graph images from Laravel Go page templates.
package ogimage

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Config configures one application. Callbacks must be safe for concurrent use.
type Config struct {
	BaseURL          string
	Disk             string
	Path             string
	Width            int
	Height           int
	Format           string
	Quality          int
	PreviewParameter string
	MaxAge           time.Duration
	MetadataTTL      time.Duration
	LockTimeout      time.Duration
	// RemoteDisk redirects image requests to the disk's public URL.
	RemoteDisk          bool
	Driver              Driver
	ConfigureScreenshot func(*Screenshot)
	Fallback            func(*web.Request) (string, error)
	ResolveURL          func(*web.Request) (string, error)
	Actions             Actions
}

// Actions replace PHP's generate, fallback injection and screenshot rendering actions.
// The Default methods on Service can be called to decorate the built-in behavior.
type Actions struct {
	Generate         func(*web.Request, *Service, string) *web.Response
	InjectFallback   func(*web.Request, *Service, string) (string, error)
	RenderScreenshot func(context.Context, *Service, string) (string, error)
}

// Package installs routes, web middleware, views and console commands.
type Package struct{ configure []func(*Config) }

// New applies code configuration after environment defaults at registration time.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

//go:embed resources/views
var views embed.FS

// Register creates fresh, application-scoped state on each registration.
func (p *Package) Register(app *laravel.Registrar) error {
	e := app.Env()
	c := Config{
		BaseURL:          app.Config().App.URL,
		Disk:             e.String("OG_IMAGE_DISK", "public"),
		Path:             e.String("OG_IMAGE_PATH", "og-images"),
		Width:            e.Int("OG_IMAGE_WIDTH", 1200),
		Height:           e.Int("OG_IMAGE_HEIGHT", 630),
		Format:           e.String("OG_IMAGE_FORMAT", "jpeg"),
		Quality:          e.Int("OG_IMAGE_QUALITY", 0),
		PreviewParameter: e.String("OG_IMAGE_PREVIEW_PARAMETER", "ogimage"),
		MaxAge:           time.Duration(e.Int("OG_IMAGE_MAX_AGE", 86400)) * time.Second,
		MetadataTTL:      time.Duration(e.Int("OG_IMAGE_METADATA_TTL", 2592000)) * time.Second,
		LockTimeout:      time.Duration(e.Int("OG_IMAGE_LOCK_TIMEOUT", 60)) * time.Second,
	}
	if err := e.Err(); err != nil {
		return err
	}
	for _, change := range p.configure {
		change(&c)
	}
	if err := c.validate(); err != nil {
		return err
	}
	if c.Driver == nil {
		c.Driver = BrowsershotDriver{}
	}
	if _, ok := app.Config().Filesystems.Disks[c.Disk]; !ok {
		return fmt.Errorf("ogimage: unknown disk %q", c.Disk)
	}
	switch app.Config().Filesystems.Disks[c.Disk].(type) {
	case config.S3Disk, config.CloudDisk:
		c.RemoteDisk = true
	}
	s := &Service{config: c}
	app.Services(s)
	files, err := fs.Sub(views, "resources/views")
	if err != nil {
		return err
	}
	app.Views("og-image", files)
	app.Bare(func(r *routing.Router, _ *config.Config) {
		r.Get("/og-image/{filename}", s.Response).Name("og-image.serve")
	})
	app.Middleware(func(m *laravel.Middleware) { m.Web.Append(Render{}) })
	app.Commands(&ClearCommand{}, &GenerateCommand{})
	return nil
}

func (c Config) validate() error {
	if err := httpURL(c.BaseURL); err != nil {
		return err
	}
	if c.Disk == "" || c.Path == "" || strings.Contains(c.Path, "\\") || strings.HasPrefix(c.Path, "/") {
		return fmt.Errorf("ogimage: disk and a relative storage path are required")
	}
	for _, part := range strings.Split(c.Path, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("ogimage: invalid storage path")
		}
	}
	if c.PreviewParameter == "" || c.MaxAge < 0 || c.MetadataTTL <= 0 || c.LockTimeout <= 0 {
		return fmt.Errorf("ogimage: invalid preview parameter or cache/lock duration")
	}
	if c.Width <= 0 || c.Height <= 0 || c.Format == "" || c.Quality < 0 || c.Quality > 100 {
		return fmt.Errorf("ogimage: invalid image dimensions, format or quality")
	}
	return (Options{Width: c.Width, Height: c.Height, Format: c.Format}).validate()
}

func httpURL(value string) error {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("ogimage: expected an absolute HTTP(S) URL without credentials")
	}
	return nil
}

// From returns the service installed in the context's application.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

var _ laravel.Package = (*Package)(nil)
