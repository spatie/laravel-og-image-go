package ogimage

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/storage"
)

// ClearCommand deletes files directly in the configured image directory.
type ClearCommand struct{}

func (*ClearCommand) Name() string { return "og-image:clear" }
func (*ClearCommand) Description() string {
	return "Delete all generated OG images from the configured disk"
}
func (*ClearCommand) Run(ctx context.Context, c *console.Console) error {
	s := From(ctx)
	disk := storage.Use(s.config.Disk)
	count := 0
	for path, err := range disk.Files(ctx, s.config.Path) {
		if err != nil {
			return err
		}
		if err := disk.Delete(ctx, path); err != nil {
			return err
		}
		count++
	}
	if count == 0 {
		c.Info("No OG images found.")
	} else {
		c.Infof("Deleted %d OG image(s).", count)
	}
	return nil
}

// GenerateCommand pre-generates each trusted URL and continues after individual failures.
type GenerateCommand struct{}

func (*GenerateCommand) Name() string        { return "og-image:generate" }
func (*GenerateCommand) Description() string { return "Pre-generate OG images for one or more URLs" }
func (*GenerateCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "urls", Required: true, Many: true}}
}
func (*GenerateCommand) Run(ctx context.Context, c *console.Console) error {
	succeeded := 0
	for _, u := range c.Args {
		image, err := From(ctx).GenerateForURL(ctx, u)
		if err != nil {
			c.Errorf("Failed: %s - %s", u, err)
			continue
		}
		succeeded++
		c.Infof("Generated: %s -> %s", u, image)
	}
	c.Infof("Done. %d/%d OG image(s) generated.", succeeded, len(c.Args))
	if succeeded != len(c.Args) {
		return console.Exit(1)
	}
	return nil
}
