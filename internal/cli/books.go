package cli

import (
	"fmt"
	"time"

	"github.com/gamepunk/ink-cli/internal/ereader"
	"github.com/gamepunk/ink-cli/internal/kindle"
	"github.com/spf13/cobra"
)

// NewBooksCmd creates the `ink books` command.
func NewBooksCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "books",
		Short: "List books on connected e-reader",
		RunE: func(cmd *cobra.Command, args []string) error {
			dev, err := ereader.Detect()
			if err != nil {
				return err
			}
			if dev.Brand() != ereader.BrandKindle {
				return fmt.Errorf("only Kindle is supported (detected: %s)", dev.Brand())
			}

			books, err := kindle.ListBooks(dev.Path())
			if err != nil {
				return err
			}

			if len(books) == 0 {
				fmt.Printf("\n  %sNo books found in documents/%s\n\n", dim, reset)
				return nil
			}

			fmt.Printf("\n%s  Books on %s  (%d)%s\n", bold, dev.Model(), len(books), reset)
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			fmt.Printf("  %-35s %-6s %8s  %s\n", "Title", "Format", "Size", "Last Read")
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)

			for _, b := range books {
				title := truncate(b.Title, 35)
				size := kindle.FormatSize(b.Size)
				when := formatTimeAgo(b.Modified)
				flag := " "
				if b.HasSDR {
					flag = green + "*" + reset
				}

				fmt.Printf("  %s%-35s%s %s%-6s%s %s%8s%s  %s%s%s\n",
					flag, title, reset,
					dim, b.Format, reset,
					dim, size, reset,
					dim, when, reset,
				)
			}

			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			fmt.Printf("  %s*%s = has reading progress (SDR)\n", green, reset)
			fmt.Println()
			return nil
		},
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

func formatTimeAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}
