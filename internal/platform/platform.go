package platform

import (
	"os"
	"runtime"
)

// FindFont tries to locate a system serif font for screensaver generation.
// Returns the path to a TTF font file, or empty string if none found.
func FindFont() string {
	for _, p := range fontPaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func fontPaths() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/System/Library/Fonts/Georgia.ttf",
			"/System/Library/Fonts/Supplemental/Georgia.ttf",
			"/Library/Fonts/Georgia.ttf",
			"/System/Library/Fonts/NewYork.ttf",
		}
	case "linux":
		return []string{
			"/usr/share/fonts/truetype/liberation/LiberationSerif-Regular.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
			"/usr/share/fonts/truetype/noto/NotoSerif-Regular.ttf",
			"/usr/share/fonts/TTF/DejaVuSerif.ttf",
		}
	case "windows":
		return []string{
			`C:\Windows\Fonts\georgia.ttf`,
			`C:\Windows\Fonts\Georgia.ttf`,
			`C:\Windows\Fonts\times.ttf`,
		}
	default:
		return nil
	}
}

// FindKindle locates a connected Kindle device.
func FindKindle() string {
	for _, p := range kindlePaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func kindlePaths() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/Volumes/Kindle",
			"/Volumes/Kindle 1",
			"/Volumes/Kindle 2",
		}
	case "linux":
		user := os.Getenv("USER")
		paths := []string{
			"/media/Kindle",
			"/media/kindle",
			"/mnt/Kindle",
			"/mnt/kindle",
		}
		if user != "" {
			paths = append(paths, "/run/media/"+user+"/Kindle")
		}
		return paths
	case "windows":
		return []string{"D:\\", "E:\\", "F:\\", "G:\\"}
	default:
		return nil
	}
}
