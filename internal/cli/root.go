package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// color codes
const (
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
