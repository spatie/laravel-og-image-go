package ogimage_test

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/spatie/browsershot-go"
	ogimage "github.com/spatie/laravel-og-image-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestDefaultDriverRegistration(t *testing.T) {
	client := newApp(t, func(c *ogimage.Config) { c.Driver = nil })
	client.Get("/view").AssertOK().AssertSee("og:image")
}

func TestBrowserGeneration(t *testing.T) {
	if os.Getenv("OG_IMAGE_INTEGRATION") != "1" {
		t.Skip("set OG_IMAGE_INTEGRATION=1 with Node, Puppeteer and Chrome installed")
	}
	testDriverGeneration(t, false)
}

func TestTakumiGeneration(t *testing.T) {
	if os.Getenv("OG_IMAGE_TAKUMI_INTEGRATION") != "1" {
		t.Skip("set OG_IMAGE_TAKUMI_INTEGRATION=1 with Takumi installed")
	}
	testDriverGeneration(t, true)
}

func testDriverGeneration(t *testing.T, takumi bool) {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	t.Cleanup(server.Close)
	baseURL := "http://" + server.Listener.Addr().String()
	env := config.NewEnv(map[string]string{
		"APP_ENV": "testing", "APP_URL": baseURL, "APP_KEY": crypt.GenerateKey(crypt.AES256CBC),
		"SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync", "OTEL_SDK_DISABLED": "true",
	})
	cfg := config.FromEnv(env)
	cfg.Filesystems.Disks["public"] = config.LocalDisk{Root: t.TempDir(), Public: true}
	const card = `<main id="card">OG Image</main>`
	app, err := laravel.New(laravel.Options{
		Env: env, Config: cfg,
		Packages: []laravel.Package{ogimage.New(func(c *ogimage.Config) {
			c.Width, c.Height, c.Format, c.Quality = 322, 174, "png", 80
			c.ConfigureScreenshot = func(s *ogimage.Screenshot) {
				s.Scale, s.WaitUntil, s.Delay = 1.5, "networkidle0", 10*time.Millisecond
			}
			c.Driver = ogimage.BrowsershotDriver{Configure: func(b *browsershot.Browsershot) {
				b.NoSandbox().Timeout(25 * time.Second).WaitForSelector("#card")
				if path := os.Getenv("BROWSERSHOT_CHROME_PATH"); path != "" {
					b.SetChromePath(path)
				}
				if path := os.Getenv("BROWSERSHOT_NODE_MODULE_PATH"); path != "" {
					b.SetNodeModulePath(path)
				}
			}}
			if takumi {
				c.Driver = ogimage.TakumiDriver{BinaryPath: os.Getenv("TAKUMI_BINARY")}
				c.ConfigureScreenshot = func(s *ogimage.Screenshot) { s.Scale = 1.5 }
			}
		})},
		Routes: laravel.Routes{Web: func(r *routing.Router, _ *config.Config) {
			r.Get("/page", func(*web.Request) *web.Response {
				head := `<link rel="stylesheet" href="/card.css">`
				if takumi {
					head = `<style>main{width:100%;height:100%;background:#126e42}</style>`
				}
				return web.HTML(`<html><head>` + head + `</head><body>Hidden from the screenshot<template data-og-image>` + card + `</template></body></html>`)
			})
			r.Get("/card.css", func(*web.Request) *web.Response {
				return web.Text(`main{width:100%;height:100%;background:#126e42}`).WithHeader("Content-Type", "text/css")
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	server.Config.Handler = app
	server.Start()
	get := func(t *testing.T, path string) []byte {
		t.Helper()
		response, err := server.Client().Get(baseURL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status %d, %v, %s", path, response.StatusCode, err, data)
		}
		return data
	}
	hash := ogimage.Hash(card, ogimage.Options{})
	if !strings.Contains(string(get(t, "/page")), `/og-image/`+hash+`.png`) {
		t.Fatal("page has no generated image URL")
	}
	for _, format := range []string{"png", "jpg", "webp"} {
		t.Run(format, func(t *testing.T) {
			path := "/og-image/" + hash + "." + format
			data := get(t, path)
			if format == "webp" {
				if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
					t.Fatal("not a WebP image")
				}
			} else {
				img, encoding, err := image.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				want := format
				if want == "jpg" {
					want = "jpeg"
				}
				if encoding != want || img.Bounds().Dx() != 483 || img.Bounds().Dy() != 261 {
					t.Fatalf("image = %s %v, want %s 483×261", encoding, img.Bounds(), want)
				}
				r, g, b, _ := img.At(440, 220).RGBA()
				if r>>8 < 15 || r>>8 > 21 || g>>8 < 107 || g>>8 > 113 || b>>8 < 63 || b>>8 > 69 {
					t.Fatalf("inherited CSS pixel = %d,%d,%d", r>>8, g>>8, b>>8)
				}
			}
			if !bytes.Equal(data, get(t, path)) {
				t.Fatal("cached image bytes changed")
			}
		})
	}
}
