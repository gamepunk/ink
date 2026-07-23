package cli

import (
	"fmt"
	"os"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/spf13/cobra"
)

// NewUnpackCmd creates the `ink unpack` command.
func NewUnpackCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unpack <file>",
		Short: "Unpack AZW3, MOBI, or KFX ebook files",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			e := ext(path)
			base := path
			if e != "" {
				base = path[:len(path)-len(e)]
			}
			outDir := base + "-unpacked"

			if err := os.MkdirAll(outDir, 0755); err != nil {
				return err
			}

			switch ebook.DetermineUnpackType(path) {
			case "azw3":
				fmt.Println("AZW3/KF8 detected — extracting raw markup...")
				if err := ebook.UnpackAZW3(path, outDir); err != nil {
					return err
				}
				fmt.Printf("Unpacked to %s/\n", outDir)
			case "mobi":
				fmt.Println("MOBI detected — extracting raw content...")
				if err := ebook.UnpackMOBI(path, outDir); err != nil {
					return err
				}
				fmt.Printf("Dumped raw content to %s/raw_content.txt\n", outDir)
			case "kfx":
				fmt.Println("KFX detected — full unpack requires Calibre/KFX Input plugin.")
			default:
				return fmt.Errorf("unsupported format; use .azw3, .mobi, or .kfx")
			}
			return nil
		},
	}
}

// ext returns the file extension including the dot.
func ext(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
	}
	return ""
}
