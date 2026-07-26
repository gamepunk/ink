package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// color codes. These start as real ANSI escapes and are blanked out in
// init() when output shouldn't be colored (piped to a file, NO_COLOR set,
// etc.) — every command in this package just uses these as plain strings,
// so nothing else needs to change based on where output is going.
var (
	bold    = "\033[1m"
	dim     = "\033[2m"
	reset   = "\033[0m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
)

func init() {
	if !colorEnabled() {
		bold, dim, reset = "", "", ""
		red, green, yellow = "", "", ""
		blue, magenta, cyan = "", "", ""
	}
}

// colorEnabled decides whether it's safe to write ANSI color codes to
// stdout. Two things disable color: the NO_COLOR convention
// (https://no-color.org), and stdout not being a terminal — e.g.
// `ink stats file.txt > out.txt` or piping into another program, where raw
// escape codes would otherwise pollute the file/next command's input.
func colorEnabled() bool {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// NewRootCmd creates the root ink command.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ink",
		Short: "E-reader CLI toolkit",
		Long:  "Parse highlights, generate screensavers, convert formats, and maintain your Kindle — all from the terminal.",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	// Highlights / clippings
	cmd.AddCommand(NewParseCmd())
	cmd.AddCommand(NewStatsCmd())
	cmd.AddCommand(NewExportCmd())

	// Kindle tools
	cmd.AddCommand(NewDeviceCmd())
	cmd.AddCommand(NewBooksCmd())
	cmd.AddCommand(NewFirmwareCmd())
	cmd.AddCommand(NewScreensaverCmd())
	cmd.AddCommand(NewCleanCmd())

	// Conversion
	cmd.AddCommand(NewConvertCmd())
	cmd.AddCommand(NewCoverCmd())
	cmd.AddCommand(NewMetaCmd())
	cmd.AddCommand(NewUnpackCmd())

	// Web
	cmd.AddCommand(NewFetchCmd())
	cmd.AddCommand(NewDownloadCmd())

	return cmd
}

// Execute runs the root command.
func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%sError:%s %v\n", red, reset, err)
		os.Exit(1)
	}
}
