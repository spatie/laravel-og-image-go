package ogimage_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	ogimage "github.com/spatie/laravel-og-image-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

const content = `<section><h1>A &amp; B {{literal}}</h1></section>`

func newApp(t testing.TB, configure func(*ogimage.Config), with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	options := []laraveltest.Option{laraveltest.FakeDisk("public"), laraveltest.Env(map[string]string{"APP_DEBUG": "false"})}
	options = append(options, with...)
	return laraveltest.New(t, laravel.Options{
		Views: fstest.MapFS{"post.html": {Data: []byte(`<html><head><title>Post</title></head><body><template data-og-image><h1>{{.Title}}</h1></template></body></html>`)}},
		Packages: []laravel.Package{ogimage.New(func(c *ogimage.Config) {
			c.BaseURL = "https://example.test"
			c.Driver = ogimage.DriverFunc(func(context.Context, ogimage.Screenshot) ([]byte, error) { return []byte("image bytes"), nil })
			if configure != nil {
				configure(c)
			}
		})},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/view", func(r *web.Request) *web.Response {
				return web.View("post", map[string]string{"Title": "From a native view"})
			})
			route.Get("/post", func(r *web.Request) *web.Response {
				wrapped, err := ogimage.HTML(content, ogimage.Options{Width: 811, Height: 407, Format: "png"})
				if err != nil {
					return web.Fail(err)
				}
				return web.HTML(`<html><head><style>section{color:red}</style></head><body><p>Normal page</p>` + string(wrapped) + `</body></html>`)
			})
			route.Get("/fallback", func(r *web.Request) *web.Response {
				return web.HTML(`<html><head></head><body>No template</body></html>`)
			})
			route.Get("/direct", func(r *web.Request) *web.Response {
				wrapped, err := ogimage.ImageURL("https://images.test/card.png?a=1&b=2")
				if err != nil {
					return web.Fail(err)
				}
				return web.HTML(`<html><head></head><body>` + string(wrapped) + `</body></html>`)
			})
			route.Get("/json", func(r *web.Request) *web.Response {
				return web.JSON(map[string]string{"html": "<template data-og-image>Hi</template>"})
			})
		}},
	}, options...)
}

func TestPagePreviewAndLazyImage(t *testing.T) {
	var calls atomic.Int32
	client := newApp(t, func(c *ogimage.Config) {
		c.Driver = ogimage.DriverFunc(func(ctx context.Context, shot ogimage.Screenshot) ([]byte, error) {
			calls.Add(1)
			if shot.URL != "https://example.test/post?ogimage=" || shot.Width != 811 || shot.Height != 407 || shot.Format != "png" || shot.Scale != 2 {
				return nil, fmt.Errorf("unexpected screenshot: %+v", shot)
			}
			return []byte("PNG image"), nil
		})
	})
	hash := ogimage.Hash(content, ogimage.Options{Width: 811, Height: 407})
	client.Get("/post?category=go").AssertOK().AssertSee(`<meta property="og:image" content="https://example.test/og-image/` + hash + `.png">`)
	client.Get("/view").AssertOK().AssertSee("From a native view").AssertSee("og:image")
	if calls.Load() != 0 {
		t.Fatal("page rendering generated an image")
	}
	client.Get("/post?ogimage").AssertOK().AssertSee(content).AssertSee("width: 811px").AssertSee("height: 407px").AssertSee("section{color:red}").AssertDontSee("Normal page").AssertDontSee("<template")
	client.Get("/og-image/"+hash+".png").AssertOK().AssertHeader("Content-Type", "image/png").AssertHeader("Cache-Control", "public, max-age=86400").AssertSee("PNG image")
	client.Get("/og-image/" + hash + ".png").AssertOK()
	if calls.Load() != 1 {
		t.Fatalf("capture count = %d", calls.Load())
	}
	client.Disk("public").AssertContents("og-images/"+hash+".png", "PNG image")
	client.Get("/og-image/" + strings.Repeat("a", 32) + ".png").AssertNotFound()
	client.Get("/og-image/not-a-hash.png").AssertNotFound()
	client.Get("/og-image/" + hash + ".gif").AssertNotFound()
}

func TestFallbackDirectImageAndNonHTML(t *testing.T) {
	client := newApp(t, func(c *ogimage.Config) {
		c.Fallback = func(r *web.Request) (string, error) {
			if r.URL.Query().Has("skip") {
				return "", nil
			}
			return "<h1>Fallback</h1>", nil
		}
	})
	client.Get("/fallback").AssertOK().AssertSee("<template data-og-image").AssertSee("og:image")
	client.Get("/fallback?ogimage").AssertOK().AssertSee("<h1>Fallback</h1>").AssertDontSee("No template")
	client.Get("/fallback?skip").AssertOK().AssertDontSee("og:image")
	client.Get("/post").AssertOK().AssertDontSee("Fallback")
	client.Get("/direct").AssertOK().AssertSee(`content="https://images.test/card.png?a=1&amp;b=2"`)
	client.Get("/json").AssertOK().AssertDontSee("og:image")
}

func TestReplaceableActionsAndURLResolver(t *testing.T) {
	client := newApp(t, func(c *ogimage.Config) {
		c.ResolveURL = func(r *web.Request) (string, error) { return "https://internal.test" + r.URL.RequestURI(), nil }
		c.Actions.Generate = func(r *web.Request, s *ogimage.Service, filename string) *web.Response {
			return web.Text("replacement " + filename).WithStatus(202)
		}
		c.Actions.InjectFallback = func(r *web.Request, s *ogimage.Service, h string) (string, error) {
			return strings.Replace(h, "</body>", "<template data-og-image>Custom fallback</template></body>", 1), nil
		}
		c.Actions.RenderScreenshot = func(ctx context.Context, s *ogimage.Service, h string) (string, error) {
			result, err := s.DefaultRenderScreenshot(ctx, h)
			return strings.Replace(result, "<body>", "<body data-custom>", 1), err
		}
	})
	client.Get("/post?variant=one").AssertOK()
	metadata, ok, err := ogimage.From(client.Context()).Metadata(client.Context(), ogimage.Hash(content, ogimage.Options{Width: 811, Height: 407}))
	if err != nil || !ok || metadata.URL != "https://internal.test/post?variant=one" {
		t.Fatalf("metadata = %+v, %v, %v", metadata, ok, err)
	}
	client.Get("/post?ogimage").AssertOK().AssertSee("<body data-custom>")
	client.Get("/fallback").AssertOK().AssertSee("Custom fallback").AssertSee("og:image")
	client.Get("/og-image/" + strings.Repeat("a", 32) + ".png").AssertStatus(202).AssertSee("replacement")
}

func TestPageURLPreservesEscapedPath(t *testing.T) {
	client := newApp(t, func(c *ogimage.Config) { c.BaseURL = "https://example.test/app%20root" },
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.Routes.Web = func(route *routing.Router, _ *config.Config) {
				route.Get("/escaped/{slug}", func(r *web.Request) *web.Response {
					return web.HTML(`<html><head></head><body><template data-og-image>Escaped</template></body></html>`)
				})
			}
		}))
	client.Get("/escaped/one%2Ftwo?tracking=ignored").AssertOK().AssertSee("og:image")
	metadata, ok, err := ogimage.From(client.Context()).Metadata(client.Context(), ogimage.Hash("Escaped", ogimage.Options{}))
	if err != nil || !ok || metadata.URL != "https://example.test/app%20root/escaped/one%2Ftwo" {
		t.Fatalf("metadata = %+v, found = %v, error = %v", metadata, ok, err)
	}
}

func TestGenerationLockFailuresAndCancellation(t *testing.T) {
	var calls atomic.Int32
	broken := errors.New("browser failed")
	client := newApp(t, func(c *ogimage.Config) {
		c.Driver = ogimage.DriverFunc(func(ctx context.Context, s ogimage.Screenshot) ([]byte, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if calls.Add(1) == 1 {
				return nil, broken
			}
			return []byte("generated"), nil
		})
	})
	ctx := client.Context()
	s := ogimage.From(ctx)
	name := ogimage.Hash("parallel", ogimage.Options{}) + ".jpeg"
	if err := s.StoreMetadata(ctx, strings.TrimSuffix(name, ".jpeg"), ogimage.Metadata{URL: "https://example.test/parallel"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Generate(ctx, name); !errors.Is(err, broken) {
		t.Fatalf("error = %v", err)
	}
	client.Disk("public").AssertMissing("og-images/" + name)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := s.Generate(ctx, name); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("captures = %d", calls.Load())
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	other := ogimage.Hash("cancel", ogimage.Options{}) + ".jpeg"
	if err := s.StoreMetadata(ctx, strings.TrimSuffix(other, ".jpeg"), ogimage.Metadata{URL: "https://example.test/cancel"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Generate(cancelCtx, other); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

func TestPreGenerationCommandsAndRemoteServing(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.Error(w, "no", 404)
			return
		}
		fmt.Fprint(w, `<template data-og-image data-og-format="webp"><p>Remote</p></template>`)
	}))
	defer page.Close()
	client := newApp(t, func(c *ogimage.Config) { c.RemoteDisk = true; c.MaxAge = 0 })
	client.Command("og-image:generate " + page.URL + "/post " + page.URL + "/missing").AssertFailed().AssertErrorOutputContains("1/2 OG image(s) generated.")
	name := ogimage.Hash("<p>Remote</p>", ogimage.Options{}) + ".webp"
	client.WithoutRedirects().Get("/og-image/"+name).AssertStatus(301).AssertHeader("Cache-Control", "no-store")
	if err := storage.Use("public").Put(client.Context(), "og-images/nested/keep.txt", []byte("keep")); err != nil {
		t.Fatal(err)
	}
	client.Command("og-image:clear").AssertSuccessful().AssertErrorOutputContains("Deleted 1 OG image(s).")
	client.Disk("public").AssertMissing("og-images/" + name).AssertExists("og-images/nested/keep.txt")
	client.Command("og-image:clear").AssertSuccessful().AssertErrorOutputContains("No OG images found.")
}

func TestTemplateValidationAndHashCompatibility(t *testing.T) {
	for _, o := range []ogimage.Options{{Width: 800}, {Height: 400}, {Width: -1, Height: 200}, {Width: 9000, Height: 200}, {Format: "gif"}} {
		if _, err := ogimage.HTML("content", o); err == nil {
			t.Errorf("accepted %+v", o)
		}
	}
	if got := ogimage.Hash("hello", ogimage.Options{}); got != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatal(got)
	}
	if ogimage.Hash("hello", ogimage.Options{Width: 800, Height: 400}) == ogimage.Hash("hello", ogimage.Options{Width: 400, Height: 800}) {
		t.Fatal("dimensions not hashed")
	}
	if _, err := ogimage.ImageURL(`javascript:alert(1)`); err == nil {
		t.Fatal("accepted non-HTTP URL")
	}
}

func TestEnvironmentOverridesAndMetadataExpiry(t *testing.T) {
	client := newApp(t, func(c *ogimage.Config) {
		c.Width = 900
		c.MetadataTTL = time.Second
		c.Fallback = func(*web.Request) (string, error) { return "<h1>Fallback</h1>", nil }
	}, laraveltest.Env(map[string]string{"OG_IMAGE_WIDTH": "700", "OG_IMAGE_HEIGHT": "350", "OG_IMAGE_FORMAT": "webp"}))
	client.Get("/fallback?ogimage").AssertOK().AssertSee("width: 900px").AssertSee("height: 350px")
	client.Get("/fallback").AssertOK().AssertSee(".webp")
	client.Get("/post").AssertOK()
	client.Travel(2 * time.Second)
	client.Get("/og-image/" + ogimage.Hash(content, ogimage.Options{Width: 811, Height: 407}) + ".png").AssertNotFound()
}

func TestCloudflareDriver(t *testing.T) {
	client := newApp(t, nil)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond("api.cloudflare.com/*", httpclienttest.Text("encoded image"))
	driver := ogimage.CloudflareDriver{APIToken: "test-token", AccountID: "test-account"}
	bytes, err := driver.Capture(client.Context(), ogimage.Screenshot{URL: "https://example.test/post?ogimage", Width: 811, Height: 407, Format: "webp", Quality: 81, Scale: 2, WaitUntil: "networkidle0", Delay: 325 * time.Millisecond})
	if err != nil || string(bytes) != "encoded image" {
		t.Fatalf("capture = %s, %v", bytes, err)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		data := r.Data()
		viewport, _ := data["viewport"].(map[string]any)
		options, _ := data["screenshotOptions"].(map[string]any)
		return r.Method == "POST" && r.Header.Get("Authorization") == "Bearer test-token" && data["url"] == "https://example.test/post?ogimage" && viewport["width"] == float64(811) && viewport["height"] == float64(407) && viewport["deviceScaleFactor"] == float64(2) && options["type"] == "webp" && options["quality"] == float64(81) && data["waitForTimeout"] == float64(325)
	})
}

func TestOverridableScreenshotView(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Views: fstest.MapFS{"vendor/og-image/screenshot.html": {Data: []byte(`<article data-custom-layout>{{.Content}} {{.Width}}×{{.Height}}</article>`)}},
		Packages: []laravel.Package{ogimage.New(func(c *ogimage.Config) {
			c.Driver = ogimage.DriverFunc(func(context.Context, ogimage.Screenshot) ([]byte, error) { return nil, nil })
		})},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/page", func(r *web.Request) *web.Response {
				return web.HTML(`<template data-og-image><b>Custom view</b></template>`)
			})
		}},
	}, laraveltest.FakeDisk("public"), laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	client.Get("/page?ogimage").AssertOK().AssertSee(`<article data-custom-layout><b>Custom view</b> 1200×630</article>`)
}
