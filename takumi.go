package ogimage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// TakumiDriver renders preview HTML with the optional Takumi CLI, without Chrome.
// Only the preview URL is fetched. Referenced network resources are never fetched.
// Configure the driver before use and do not mutate its slices during captures.
type TakumiDriver struct {
	// BinaryPath defaults to "takumi". Use an absolute path for a custom executable.
	BinaryPath string
	// Fonts are trusted local font files, not directories exposed to the document.
	Fonts []string
	// AssetDirectories grants document access to these directories and their children.
	// Reference assets with absolute file URLs. Never grant the application root.
	AssetDirectories []string
}

func (d TakumiDriver) Capture(ctx context.Context, s Screenshot) ([]byte, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	if s.WaitUntil != "" || s.Delay != 0 {
		return nil, fmt.Errorf("ogimage: Takumi does not support browser wait conditions or delays")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ogimage: fetch Takumi preview: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("ogimage: Takumi preview returned HTTP %d", response.StatusCode)
	}
	const maxHTML = 8 << 20
	source, err := io.ReadAll(io.LimitReader(response.Body, maxHTML+1))
	if err != nil {
		return nil, err
	}
	if len(source) > maxHTML {
		return nil, fmt.Errorf("ogimage: Takumi preview exceeds 8 MiB")
	}

	dir, err := os.MkdirTemp("", "og-image-takumi-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "preview.html"), filepath.Join(dir, "image")
	if err := os.WriteFile(input, source, 0600); err != nil {
		return nil, err
	}
	format := s.Format
	if format == "jpg" {
		format = "jpeg"
	}
	args := []string{"image", input, "--output", output, "--root", dir, "--deny-warnings",
		"--width", strconv.Itoa(s.Width), "--height", strconv.Itoa(s.Height),
		"--dpr", strconv.FormatFloat(s.Scale, 'f', -1, 64), "--format", format}
	if s.Quality != 0 && format != "png" {
		args = append(args, "--quality", strconv.Itoa(s.Quality))
	}
	for _, directory := range d.AssetDirectories {
		path, err := filepath.Abs(directory)
		if err != nil {
			return nil, err
		}
		args = append(args, "--allow-read", path)
	}
	for _, font := range d.Fonts {
		path, err := filepath.Abs(font)
		if err != nil {
			return nil, err
		}
		args = append(args, "--font", path)
	}
	binary := d.BinaryPath
	if binary == "" {
		binary = "takumi"
	}
	command := exec.CommandContext(ctx, binary, args...)
	command.Dir = dir
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("ogimage: Takumi render: %w", ctx.Err())
		}
		return nil, fmt.Errorf("ogimage: Takumi render: %w: %s", err, stderr.String())
	}
	return os.ReadFile(output)
}

var _ Driver = TakumiDriver{}
