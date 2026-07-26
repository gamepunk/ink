package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/gamepunk/ink-cli/internal/ereader"
	"github.com/gamepunk/ink-cli/internal/kindle"
	"github.com/spf13/cobra"
)

func NewFirmwareCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "firmware",
		Short: "Check, download, and browse Kindle firmware versions",
		RunE:  runFirmwareInteractive,
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all Kindle models and latest firmware",
		RunE: func(cmd *cobra.Command, args []string) error {
			list := kindle.ListFirmware()
			fmt.Printf("\n%s  Kindle Firmware  (%d models)%s\n", bold, len(list), reset)
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			fmt.Printf("  %-40s %s\n", "Model", "Latest")
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			for _, item := range list {
				fmt.Printf("  %-40s %s%s%s\n", item.Model, green, item.Version, reset)
			}
			fmt.Printf("\n  %sTip:%s use %sink firmware%s for interactive mode.\n\n", dim, reset, cyan, reset)
			return nil
		},
	})

	cmd.AddCommand(newFirmwareCheckCmd())
	cmd.AddCommand(newFirmwareHistoryCmd())
	cmd.AddCommand(newFirmwareDownloadCmd())

	return cmd
}

func resolveModelKey(modelFlag string) (modelKey, displayName string, err error) {
	if modelFlag != "" {
		model, gen := kindle.GetModelInfo(modelFlag)
		if model == modelFlag {
			return "", "", fmt.Errorf("unknown model key: %s (use %sink firmware list%s)", modelFlag, cyan, reset)
		}
		return modelFlag, model + " " + gen, nil
	}

	dev, err := ereader.Detect()
	if err != nil {
		return "", "", fmt.Errorf("no e-reader found; connect via USB or use --model <key>")
	}
	if dev.Brand() != ereader.BrandKindle {
		return "", "", fmt.Errorf("only Kindle is supported (detected: %s)", dev.Brand())
	}
	if dev.ModelKey() == "" {
		return "", "", fmt.Errorf("cannot determine model; use --model <key>")
	}
	return dev.ModelKey(), dev.Model(), nil
}

// detectCurrentFirmware returns the installed firmware version of the
// connected device, or "unknown" if the model was given explicitly via
// --model (so there's no specific connected device to read from) or if no
// device is connected / detection failed.
func detectCurrentFirmware(modelFlag string) string {
	if modelFlag != "" {
		return "unknown"
	}
	dev, err := ereader.Detect()
	if err != nil || dev == nil {
		return "unknown"
	}
	return dev.Firmware()
}

func newFirmwareCheckCmd() *cobra.Command {
	var modelFlag string

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check if a firmware update is available",
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			modelKey, displayName, err := resolveModelKey(modelFlag)
			if err != nil {
				return err
			}

			current := detectCurrentFirmware(modelFlag)
			latest, available := kindle.CheckFirmware(modelKey, current)

			fmt.Printf("\n%s  Firmware Status%s\n", bold, reset)
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			fmt.Printf("  %-12s %s%s%s\n", "Device", green, displayName, reset)
			if current != "unknown" {
				fmt.Printf("  %-12s %s%s%s\n", "Current", dim, current, reset)
			}

			if latest == "" {
				fmt.Printf("  %-12s %s%s%s\n", "Status", dim, "not in database", reset)
			} else if !available {
				fmt.Printf("  %-12s %s%s%s\n", "Status", green, "Up to date ✓", reset)
			} else {
				fmt.Printf("  %-12s %s%s%s (update available)\n", "Latest", yellow, latest, reset)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&modelFlag, "model", "", "model key (e.g. kindle_paperwhite_11th)")
	return cmd
}

func newFirmwareHistoryCmd() *cobra.Command {
	var modelFlag string

	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show all firmware versions for a Kindle model",
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			modelKey, displayName, err := resolveModelKey(modelFlag)
			if err != nil {
				return err
			}

			versions := kindle.ListVersions(modelKey)
			if len(versions) == 0 {
				return fmt.Errorf("no firmware data for %s", displayName)
			}

			current := detectCurrentFirmware(modelFlag)

			fmt.Printf("\n%s  %s — Firmware History%s\n", bold, displayName, reset)
			fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
			for i, v := range versions {
				marker := "  "
				if v.Version == current {
					marker = green + "● " + reset
				} else if i == 0 {
					marker = yellow + "★ " + reset
				}
				fmt.Printf("  %s%-16s %s%s%s\n", marker, v.Version, dim, v.URL, reset)
			}
			if current != "unknown" {
				fmt.Printf("\n  %s●%s = installed   %s★%s = latest\n", green, reset, yellow, reset)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&modelFlag, "model", "", "model key (e.g. kindle_paperwhite_11th)")
	return cmd
}

func newFirmwareDownloadCmd() *cobra.Command {
	var targetVersion string
	var directURL string
	var modelFlag string

	cmd := &cobra.Command{
		Use:   "download [output]",
		Short: "Download or open Kindle firmware page",
		Long:  `Opens the official Amazon firmware page in your browser.`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			if directURL != "" {
				return downloadDirect(directURL, args)
			}

			modelKey, displayName, err := resolveModelKey(modelFlag)
			if err != nil {
				return err
			}

			url := kindle.FirmwarePageURL(modelKey, targetVersion)
			if url == "" {
				return fmt.Errorf("no firmware URL for %s", displayName)
			}

			fmt.Printf("Opening firmware page for %s", displayName)
			if targetVersion != "" {
				fmt.Printf(" v%s", targetVersion)
			}
			fmt.Println("...")
			fmt.Printf("If the page doesn't open, visit:\n  %s%s%s\n", cyan, url, reset)

			return openBrowser(url)
		},
	}

	cmd.Flags().StringVar(&targetVersion, "version", "", "specific firmware version to download")
	cmd.Flags().StringVar(&directURL, "url", "", "direct .bin URL (bypasses detection)")
	cmd.Flags().StringVar(&modelFlag, "model", "", "model key (e.g. kindle_paperwhite_11th)")
	return cmd
}

func downloadDirect(url string, args []string) error {
	outPath := "update_kindle.bin"
	if len(args) > 0 {
		outPath = args[0]
	}

	fmt.Printf("Downloading from %s...\n", url)
	if err := kindle.DownloadFirmware(url, outPath); err != nil {
		return err
	}

	// The download itself succeeded, so failing to stat the file we just
	// wrote would be surprising — but it's not impossible (e.g. something
	// else removed it, a permissions/filesystem quirk), and info would be
	// nil here, so we can't just call info.Size() unconditionally.
	if info, err := os.Stat(outPath); err == nil {
		fmt.Printf("Saved %s (%d MB)\n", outPath, info.Size()/(1024*1024))
	} else {
		fmt.Printf("Saved %s\n", outPath)
	}
	fmt.Println("To install: copy to Kindle root → Settings → Update Your Kindle")
	return nil
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported OS; open: %s", url)
	}
	return cmd.Start()
}

// runFirmwareInteractive prints a numbered list and prompts for selection.
func runFirmwareInteractive(cobraCmd *cobra.Command, args []string) error {
	list := kindle.ListFirmware()
	if len(list) == 0 {
		return fmt.Errorf("no firmware data available")
	}

	// Detect connected device
	var detectedKey string
	if dev, err := ereader.Detect(); err == nil && dev.Brand() == ereader.BrandKindle {
		detectedKey = dev.ModelKey()
	}

	// Print model list
	fmt.Printf("\n%s  Select Kindle model:%s\n\n", bold, reset)
	for i, item := range list {
		marker := " "
		if item.Key == detectedKey {
			marker = green + "*" + reset
		}
		fmt.Printf("  %s%2d.%s %s\n", dim, i+1, reset, marker+" "+item.Model)
	}
	if detectedKey != "" {
		fmt.Printf("\n  %s*%s = connected device\n", green, reset)
	}

	// Read input
	idx := readNumber(len(list))
	if idx < 0 {
		return nil
	}

	selectedKey := list[idx].Key
	m, g := kindle.GetModelInfo(selectedKey)
	displayName := m + " " + g

	// Step 2: pick version
	versions := kindle.ListVersions(selectedKey)
	fmt.Printf("\n%s  %s — versions:%s\n\n", bold, displayName, reset)
	for i, v := range versions {
		label := v.Version
		if i == 0 {
			label += " (latest)"
		}
		fmt.Printf("  %s%2d.%s %s\n", dim, i+1, reset, label)
	}

	vIdx := readNumber(len(versions))
	if vIdx < 0 {
		return nil
	}

	chosenVersion := versions[vIdx].Version
	url := kindle.FirmwarePageURL(selectedKey, chosenVersion)
	if url == "" {
		return fmt.Errorf("no URL for %s v%s", displayName, chosenVersion)
	}

	fmt.Printf("\nOpening firmware page for %s v%s...\n", displayName, chosenVersion)
	fmt.Printf("If nothing happens, visit: %s%s%s\n", cyan, url, reset)
	return openBrowser(url)
}

// readNumber prompts until the user enters a valid 1-based index, "q", or
// closes stdin (EOF reads back as ""). It loops rather than recursing on
// invalid input — the original recursive version would grow one stack
// frame per bad line, which is unbounded if input is piped from something
// noisy instead of typed by a human.
func readNumber(max int) int {
	r := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("\n  Enter number (1-%d, or q to quit): ", max)
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "q" || line == "" {
			return -1
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > max {
			fmt.Printf("  %sInvalid, try again%s\n", red, reset)
			continue
		}
		return n - 1
	}
}
