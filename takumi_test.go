package ogimage_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ogimage "github.com/spatie/laravel-og-image-go"
	"golang.org/x/image/font/gofont/goregular"
	_ "golang.org/x/image/webp"
)

func takumiDriver(t *testing.T) ogimage.TakumiDriver {
	t.Helper()
	if os.Getenv("OG_IMAGE_TAKUMI_INTEGRATION") != "1" {
		t.Skip("set OG_IMAGE_TAKUMI_INTEGRATION=1 with Takumi installed")
	}
	return ogimage.TakumiDriver{BinaryPath: os.Getenv("TAKUMI_BINARY")}
}

func TestTakumiDimensionsScaleAndFormats(t *testing.T) {
	driver := takumiDriver(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<style>body{margin:0;width:182px;height:94px;background:#126e42}</style><p>Takumi</p><script>document.body.style.background='red'</script>`)
	}))
	t.Cleanup(server.Close)
	for _, format := range []string{"png", "jpeg", "jpg", "webp"} {
		for _, scale := range []float64{1, 1.5, 2} {
			t.Run(fmt.Sprintf("%s/%g", format, scale), func(t *testing.T) {
				t.Parallel()
				data, err := driver.Capture(t.Context(), ogimage.Screenshot{
					URL: server.URL, Width: 182, Height: 94, Format: format, Scale: scale, Quality: 83,
				})
				if err != nil {
					t.Fatal(err)
				}
				img, encoding, err := image.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				want := format
				if want == "jpg" {
					want = "jpeg"
				}
				if encoding != want || img.Bounds().Dx() != int(182*scale) || img.Bounds().Dy() != int(94*scale) {
					t.Fatalf("image = %s %v, scale %g", encoding, img.Bounds(), scale)
				}
				r, g, b, _ := img.At(img.Bounds().Dx()-5, img.Bounds().Dy()-5).RGBA()
				if r>>8 > 45 || g>>8 < 90 || g>>8 > 130 || b>>8 < 45 || b>>8 > 85 {
					t.Fatalf("CSS background or script isolation failed: %d,%d,%d", r>>8, g>>8, b>>8)
				}
			})
		}
	}
}

func TestTakumiQuality(t *testing.T) {
	driver := takumiDriver(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<style>body{margin:0;width:182px;height:94px;background:linear-gradient(35deg,red,blue);font-size:24px;color:white}</style><p>Encoding quality</p>`)
	}))
	defer server.Close()
	for _, format := range []string{"png", "jpeg", "webp"} {
		t.Run(format, func(t *testing.T) {
			shot := ogimage.Screenshot{URL: server.URL, Width: 182, Height: 94, Format: format, Scale: 1, Quality: 20}
			low, err := driver.Capture(t.Context(), shot)
			if err != nil {
				t.Fatal(err)
			}
			shot.Quality = 90
			high, err := driver.Capture(t.Context(), shot)
			if err != nil {
				t.Fatal(err)
			}
			if format == "png" {
				if !bytes.Equal(low, high) {
					t.Fatal("PNG should ignore quality")
				}
			} else if len(high) <= len(low) {
				t.Fatalf("quality did not increase encoded detail: low %d bytes, high %d bytes", len(low), len(high))
			}
		})
	}
}

func TestTakumiLocalAssetsAndFonts(t *testing.T) {
	driver := takumiDriver(t)
	assets := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(assets, name)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	font := write("go.ttf", goregular.TTF)
	tile := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			tile.Set(x, y, color.RGBA{180, 60, 30, 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, tile); err != nil {
		t.Fatal(err)
	}
	write("tile.png", encoded.Bytes())
	write("base.css", []byte(`body{margin:0;width:182px;height:94px;background-image:url(tile.png);font-family:Go}`))
	css := write("card.css", []byte(`@import 'base.css';`))
	fileURL := func(path string) string {
		path = filepath.ToSlash(path)
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		return (&url.URL{Scheme: "file", Path: path}).String()
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<link rel="stylesheet" href="%s"><p>Local font</p>`, fileURL(css))
	}))
	defer server.Close()
	shot := ogimage.Screenshot{URL: server.URL, Width: 182, Height: 94, Format: "png", Scale: 1}
	if _, err := driver.Capture(t.Context(), shot); err == nil {
		t.Fatal("document read assets without permission")
	}
	driver.AssetDirectories, driver.Fonts = []string{assets}, []string{font}
	data, err := driver.Capture(t.Context(), shot)
	if err != nil {
		t.Fatal(err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := color.NRGBAModel.Convert(img.At(170, 80)); got != (color.NRGBA{180, 60, 30, 255}) {
		t.Fatalf("local stylesheet/import/image pixel = %v", got)
	}
	outside := filepath.Join(t.TempDir(), "outside.css")
	if err := os.WriteFile(outside, []byte(`body{background:red}`), 0600); err != nil {
		t.Fatal(err)
	}
	write("card.css", []byte(`@import '`+fileURL(outside)+`';`))
	if _, err := driver.Capture(t.Context(), shot); err == nil {
		t.Fatal("an allowed stylesheet read outside the allowed directory")
	}
	t.Run("symlink escape", func(t *testing.T) {
		if err := os.Symlink(outside, filepath.Join(assets, "escape.css")); err != nil {
			t.Skipf("cannot create symlinks: %v", err)
		}
		write("card.css", []byte(`@import 'escape.css';`))
		if _, err := driver.Capture(t.Context(), shot); err == nil {
			t.Fatal("an allowed stylesheet followed a symlink outside the allowed directory")
		}
	})
	write("card.css", []byte(`@import 'base.css';`))
	driver.Fonts = []string{filepath.Join(assets, "missing.ttf")}
	if _, err := driver.Capture(t.Context(), shot); err == nil {
		t.Fatal("missing font should fail")
	}
}

func TestTakumiDoesNotFetchResourcesOrFollowRedirects(t *testing.T) {
	driver := takumiDriver(t)
	var hits atomic.Int32
	resource := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer resource.Close()
	for _, source := range []string{
		`<link rel="stylesheet" href="` + resource.URL + `/style.css">`,
		`<img src="` + resource.URL + `/image.png">`,
		`<style>@font-face{font-family:Remote;src:url(` + resource.URL + `/font.woff2)}body{font-family:Remote}</style><p>Font</p>`,
	} {
		t.Run(source, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, source) }))
			defer server.Close()
			_, err := driver.Capture(t.Context(), ogimage.Screenshot{URL: server.URL, Width: 100, Height: 50, Format: "png", Scale: 1})
			if err == nil {
				t.Fatal("network resource should fail instead of silently disappearing")
			}
		})
	}
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, resource.URL, http.StatusFound) }))
	defer redirect.Close()
	if _, err := driver.Capture(t.Context(), ogimage.Screenshot{URL: redirect.URL, Width: 100, Height: 50, Format: "png", Scale: 1}); err == nil {
		t.Fatal("preview redirect should fail")
	}
	if hits.Load() != 0 {
		t.Fatalf("made %d forbidden network requests", hits.Load())
	}
}

func TestTakumiPreviewFailuresAndCancellation(t *testing.T) {
	driver := ogimage.TakumiDriver{BinaryPath: filepath.Join(t.TempDir(), "missing-takumi")}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/large":
			fmt.Fprint(w, strings.Repeat("x", (8<<20)+1))
		case "/slow":
			<-r.Context().Done()
		default:
			fmt.Fprint(w, "<p>Card</p>")
		}
	}))
	defer server.Close()
	for _, path := range []string{"/missing", "/large", "/binary"} {
		t.Run(path, func(t *testing.T) {
			_, err := driver.Capture(t.Context(), ogimage.Screenshot{URL: server.URL + path, Width: 100, Height: 50, Format: "png", Scale: 1})
			if err == nil {
				t.Fatal("expected failure")
			}
			want := map[string]string{"/missing": "HTTP 404", "/large": "exceeds 8 MiB", "/binary": "Takumi render"}[path]
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("error = %v, want %s", err, want)
			}
		})
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, err := driver.Capture(ctx, ogimage.Screenshot{URL: server.URL + "/slow", Width: 100, Height: 50, Format: "png", Scale: 1})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation = %v", err)
	}
	for _, shot := range []ogimage.Screenshot{
		{URL: server.URL, Width: 100, Height: 50, Format: "png", Scale: 1, WaitUntil: "networkidle0"},
		{URL: server.URL, Width: 100, Height: 50, Format: "png", Scale: 1, Delay: time.Second},
		{URL: server.URL, Width: 0, Height: 50, Format: "png", Scale: 1},
	} {
		if _, err := driver.Capture(t.Context(), shot); err == nil {
			t.Fatal("unsupported screenshot should fail")
		}
	}
}
