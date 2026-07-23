package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ereader"
	"github.com/gamepunk/ink-cli/internal/kindle"
	"github.com/gamepunk/ink-cli/internal/platform"
	"github.com/spf13/cobra"
)

// NewScreensaverCmd creates the `ink screensaver` command.
func NewScreensaverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "screensaver <text> [style]",
		Aliases: []string{"ss"},
		Short:   "Generate or install e-reader screensavers",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := args[0]
			style := "dark"
			if len(args) > 1 {
				style = args[1]
			}
			out := "ereader-screensaver.png"
			if len(args) > 2 {
				out = args[2]
			}

			fontPath := platform.FindFont()
			if fontPath == "" {
				return fmt.Errorf("no system serif font found; install Georgia, Liberation Serif, or DejaVu Serif")
			}

			if err := kindle.GenScreensaver(text, style, fontPath, out); err != nil {
				return err
			}
			fmt.Printf("Saved %s\n", out)
			return nil
		},
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "install <file>",
		Short: "Copy screensaver to connected e-reader",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dev, err := ereader.Detect()
			if err != nil {
				return err
			}

			switch dev.Brand() {
			case ereader.BrandKindle:
				fmt.Printf("Kindle at %s\n", dev.Path())
				if err := kindle.InstallScreensaver(dev.Path(), args[0]); err != nil {
					return err
				}
			case ereader.BrandKobo:
				return fmt.Errorf("Kobo screensaver install not yet implemented; manually copy to %s/.kobo/screensaver/", dev.Path())
			default:
				return fmt.Errorf("screensaver install not supported for %s", dev.Brand())
			}

			fmt.Printf("Copied %s\n", args[0])
			fmt.Println("Eject device to apply.")
			return nil
		},
	})

	return cmd
}
