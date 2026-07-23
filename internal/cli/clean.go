package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/gamepunk/ink-cli/internal/ereader"
	"github.com/spf13/cobra"
)

// NewCleanCmd creates the `ink clean` command.
func NewCleanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clean [path]",
		Short: "Remove orphaned files from e-reader",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var base string
			if len(args) > 0 {
				base = args[0]
			} else {
				dev, err := ereader.Detect()
				if err != nil {
					return fmt.Errorf("no e-reader found; connect via USB or specify path")
				}
				base = dev.Path()
			}

			cleaned, err := ebook.CleanOrphans(base)
			if err != nil {
				return err
			}
			fmt.Printf("Cleaned %d orphaned SDR folder(s)\n", cleaned)
			return nil
		},
	}
}
