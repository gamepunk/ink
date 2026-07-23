package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ebook"
	"github.com/spf13/cobra"
)

// NewMetaCmd creates the `ink meta` command group.
func NewMetaCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "meta",
		Short: "Show or edit EPUB metadata",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "show <epub>",
		Short: "Display EPUB metadata (title, author, etc.)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			meta, err := ebook.ReadMetadata(args[0])
			if err != nil {
				return err
			}

			fmt.Printf("\n%s  EPUB Metadata%s\n", bold, reset)
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)

			printField("Title", meta.Title, green)
			printField("Author", meta.Creator, green)
			printField("Publisher", meta.Publisher, dim)
			printField("Date", meta.Date, dim)
			printField("Language", meta.Language, dim)
			printField("Identifier", meta.Identifier, dim)
			if len(meta.Subjects) > 0 {
				fmt.Printf("  %-12s ", "Subjects")
				for i, s := range meta.Subjects {
					if i > 0 {
						fmt.Print(", ")
					}
					fmt.Printf("%s%s%s", cyan, s, reset)
				}
				fmt.Println()
			}
			if meta.CoverImage != "" {
				printField("Cover", meta.CoverImage, dim)
			}
			if meta.Description != "" {
				desc := meta.Description
				if len(desc) > 80 {
					desc = desc[:77] + "..."
				}
				printField("Description", desc, dim)
			}
			fmt.Println()
			return nil
		},
	})

	cmd.AddCommand(newMetaSetCmd())

	return cmd
}

func newMetaSetCmd() *cobra.Command {
	var title, author string

	cmd := &cobra.Command{
		Use:   "set <epub> [output]",
		Short: "Edit EPUB metadata (title, author)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			if title == "" && author == "" {
				return fmt.Errorf("at least one of --title or --author is required")
			}

			out := args[0]
			if len(args) > 1 {
				out = args[1]
			}

			updates := make(map[string]string)
			if title != "" {
				updates["title"] = title
			}
			if author != "" {
				updates["author"] = author
			}

			if err := ebook.SetMetadata(args[0], out, updates); err != nil {
				return err
			}

			fmt.Printf("Updated metadata → %s\n", out)
			return nil
		},
	}

	cmd.Flags().StringVar(&title, "title", "", "new title")
	cmd.Flags().StringVar(&author, "author", "", "new author")
	return cmd
}

func printField(label, value, color string) {
	if value != "" {
		fmt.Printf("  %-12s %s%s%s\n", label, color, value, reset)
	}
}
