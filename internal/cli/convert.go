package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/spf13/cobra"
)

// NewConvertCmd creates the `ink convert` command.
func NewConvertCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "convert <subcommand>",
		Aliases: []string{"cv"},
		Short:   "Convert between ebook formats",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "epub-to-kepub <in.epub> <out.kepub.epub>",
		Short: "Convert EPUB to KEPUB (Kobo enhanced)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := ebook.EPUB2Kepub(args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("Converted %s → %s\n", args[0], args[1])
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "cbz-to-epub <in.cbz> <out.epub>",
		Short: "Convert CBZ (comic archive) to EPUB",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := ebook.CBZ2Epub(args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("Converted %s → %s\n", args[0], args[1])
			return nil
		},
	})

	return cmd
}
