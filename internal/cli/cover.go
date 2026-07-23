package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/spf13/cobra"
)

// NewCoverCmd creates the `ink cover` command.
func NewCoverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cover <subcommand>",
		Short: "Extract or replace EPUB covers",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "extract <epub> [output]",
		Short: "Extract cover image from EPUB",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := "cover.jpg"
			if len(args) > 1 {
				out = args[1]
			}
			if err := ebook.ExtractCover(args[0], out); err != nil {
				return err
			}
			fmt.Printf("Extracted cover to %s\n", out)
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "replace <epub> <image> [output]",
		Short: "Replace cover image in EPUB",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := args[0]
			if len(args) > 2 {
				out = args[2]
			}
			if err := ebook.ReplaceCover(args[0], args[1], out); err != nil {
				return err
			}
			fmt.Printf("Replaced cover → %s\n", out)
			return nil
		},
	})

	return cmd
}
