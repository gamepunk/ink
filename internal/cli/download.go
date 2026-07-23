package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gamepunk/ink-cli/internal/gutenberg"
	"github.com/spf13/cobra"
)

// NewDownloadCmd creates the `ink download` command.
func NewDownloadCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "download <id>",
		Aliases: []string{"dl"},
		Short:   "Download free ebooks from Project Gutenberg",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Enter a numeric Project Gutenberg ID.\n")
				fmt.Fprintf(os.Stderr, "Find IDs at: https://www.gutenberg.org/ebooks/\n")
				return fmt.Errorf("invalid ebook ID: %s", args[0])
			}

			fmt.Printf("Downloading ebook #%d ...\n", id)
			filename, n, err := gutenberg.DownloadByID(id)
			if err != nil {
				return err
			}

			fmt.Printf("Downloaded %s (%s)\n", filename, gutenberg.FormatBytes(n))
			return nil
		},
	}
}
