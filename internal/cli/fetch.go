package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/spf13/cobra"
)

// NewFetchCmd creates the `ink fetch` command.
func NewFetchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fetch <url> [output.epub]",
		Short: "Save a webpage as EPUB",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetURL := args[0]
			outPath := "article.epub"
			if len(args) > 1 {
				outPath = args[1]
			}

			fmt.Printf("Fetching %s ...\n", targetURL)
			result, err := ebook.FetchWebpage(targetURL)
			if err != nil {
				return err
			}

			if err := ebook.BuildEPUB(result, targetURL, outPath); err != nil {
				return err
			}

			fmt.Printf("Saved %s (%d bytes)\n", outPath, len(result.Content))
			return nil
		},
	}
}
