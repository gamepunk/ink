package cli

import (
	"fmt"
	"strings"

	"github.com/gamepunk/ink-cli/internal/kindle"
	"github.com/spf13/cobra"
)

// NewParseCmd creates the `ink parse` (alias: highlights) command.
func NewParseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "parse <file>",
		Aliases: []string{"highlights"},
		Short:   "Parse My Clippings.txt into markdown",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hs, err := kindle.ParseClippings(args[0])
			if err != nil {
				return err
			}
			exportHighlights(hs, "markdown")
			return nil
		},
	}
	return cmd
}

// NewStatsCmd creates the `ink stats` command.
func NewStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats <file>",
		Short: "Show reading statistics from My Clippings.txt",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hs, err := kindle.ParseClippings(args[0])
			if err != nil {
				return err
			}
			printStats(hs)
			return nil
		},
	}
}

// NewExportCmd creates the `ink export` command.
func NewExportCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "export <file>",
		Short: "Export highlights as markdown, csv, or text",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hs, err := kindle.ParseClippings(args[0])
			if err != nil {
				return err
			}
			exportHighlights(hs, format)
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "markdown", "output format: markdown, csv, text")
	return cmd
}

func printStats(hs []kindle.Highlight) {
	s := kindle.ComputeStats(hs)

	fmt.Printf("\n%s  Reading Statistics%s\n", bold, reset)
	fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
	fmt.Printf("  %-16s %s%d%s\n", "Books", green, s.Books, reset)
	fmt.Printf("  %-16s %s%d%s\n", "Highlights", green, s.Highlights, reset)
	fmt.Printf("  %-16s %s%s%s\n", "Words", green, formatNum(s.Words), reset)
	fmt.Printf("  %-16s %s%d%s\n\n", "Months active", green, s.MonthsActive, reset)

	fmt.Printf("  %sTop books%s\n", bold, reset)
	for i, b := range s.TopBooks {
		if i >= 5 {
			break
		}
		fmt.Printf("    %s%2d.%s %s%s%s (%d highlights)\n", dim, i+1, reset, cyan, b.Name, reset, b.Count)
	}
}

func formatNum(n int) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d", n), "0"), ".")
}

func exportHighlights(hs []kindle.Highlight, format string) {
	switch format {
	case "csv":
		fmt.Println("Book,Author,Highlight,Page,Location,Date")
		for _, h := range hs {
			fmt.Printf("\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\"\n",
				h.Book, h.Author, strings.ReplaceAll(h.Text, "\"", "\"\""), h.Page, h.Location, h.Date)
		}
	case "text":
		for title, items := range kindle.GroupByBook(hs) {
			fmt.Printf("%s\n%s\n\n", title, strings.Repeat("=", len(title)))
			for _, h := range items {
				fmt.Println(h.Text)
				if h.Location != "" {
					fmt.Printf("(Location %s)\n", h.Location)
				}
				fmt.Println()
			}
		}
	default:
		fmt.Print("# Kindle Highlights\n\n")
		for title, items := range kindle.GroupByBook(hs) {
			a := ""
			if len(items) > 0 {
				a = items[0].Author
			}
			fmt.Printf("## %s — %s\n\n", title, a)
			for _, h := range items {
				fmt.Printf("> %s\n\n", h.Text)
				if h.Location != "" || h.Page != "" {
					parts := []string{}
					if h.Location != "" {
						parts = append(parts, "Location "+h.Location)
					}
					if h.Page != "" {
						parts = append(parts, "Page "+h.Page)
					}
					fmt.Println(strings.Join(parts, " · ") + "\n")
				}
			}
		}
	}
}
