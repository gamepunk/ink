package kindle

import (
	"fmt"
	"os"
	"strings"

	"github.com/fogleman/gg"
)

// GenScreensaver generates a Kindle screensaver PNG image.
func GenScreensaver(text, style, fontPath, out string) error {
	const W, H = 1072, 1448
	dc := gg.NewContext(W, H)

	switch style {
	case "light":
		dc.SetRGB(0.96, 0.94, 0.92)
	case "warm":
		dc.SetRGB(0.98, 0.95, 0.88)
	default:
		dc.SetRGB(0.10, 0.10, 0.18)
	}
	dc.Clear()

	// Decorative line
	if style == "dark" {
		dc.SetRGBA(1, 1, 1, 0.15)
	} else {
		dc.SetRGBA(0, 0, 0, 0.10)
	}
	dc.SetLineWidth(1)
	dc.DrawLine(200, 650, 872, 650)
	dc.Stroke()

	// Main text
	if style == "dark" {
		dc.SetRGB(0.91, 0.89, 0.87)
	} else {
		dc.SetRGB(0.17, 0.14, 0.09)
	}
	if err := dc.LoadFontFace(fontPath, 52); err != nil {
		return fmt.Errorf("loading font %s: %w", fontPath, err)
	}
	dc.DrawStringWrapped(text, 536, 580, 0.5, 0.5, 700, 1.5, gg.AlignCenter)

	// Footer
	if style != "dark" {
		dc.SetRGBA(0, 0, 0, 0.20)
	} else {
		dc.SetRGBA(1, 1, 1, 0.25)
	}
	if err := dc.LoadFontFace(fontPath, 28); err != nil {
		return fmt.Errorf("loading font %s: %w", fontPath, err)
	}
	dc.DrawStringWrapped("Inksky.org", 536, 1380, 0.5, 0.5, 700, 1.5, gg.AlignCenter)

	return dc.SavePNG(out)
}

// InstallScreensaver copies a PNG to the Kindle's screensaver directory.
func InstallScreensaver(kindlePath, src string) error {
	imgDir := kindlePath + "/images"
	bakDir := kindlePath + "/images-backup"

	// Backup existing images
	if ents, err := os.ReadDir(imgDir); err == nil && len(ents) > 0 {
		if err := os.MkdirAll(bakDir, 0755); err != nil {
			return err
		}
		for _, e := range ents {
			if !e.IsDir() {
				data, err := os.ReadFile(imgDir + "/" + e.Name())
				if err != nil {
					return err
				}
				if err := os.WriteFile(bakDir+"/"+e.Name(), data, 0644); err != nil {
					return err
				}
			}
		}
	}

	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", src, err)
	}

	if err := os.MkdirAll(imgDir, 0755); err != nil {
		return err
	}

	name := "screensaver.png"
	if i := strings.LastIndex(src, "/"); i != -1 {
		name = src[i+1:]
	}
	if err := os.WriteFile(imgDir+"/"+name, data, 0644); err != nil {
		return err
	}

	// Trigger Kindle restart
	return os.WriteFile(kindlePath+"/trigger_restart", []byte{}, 0644)
}
