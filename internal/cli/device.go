package cli

import (
	"fmt"

	"github.com/gamepunk/ink-cli/internal/ereader"
	"github.com/spf13/cobra"
)

// NewDeviceCmd creates the `ink device` command.
func NewDeviceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "device",
		Short: "Show connected e-reader information",
		RunE: func(cmd *cobra.Command, args []string) error {
			dev, err := ereader.Detect()
			if err != nil {
				return err
			}

			printDeviceInfo(dev)

			// Check for additional devices
			all := ereader.FindAll()
			if len(all) > 1 {
				for _, d := range all {
					if d.Path() != dev.Path() {
						fmt.Println()
						printDeviceInfo(d)
					}
				}
			}
			return nil
		},
	}
}

func printDeviceInfo(d ereader.Device) {
	fmt.Printf("\n%s  Device Info%s\n", bold, reset)
	fmt.Printf("  %s━━━━━━━━━━━━━━━━━━━━%s\n", dim, reset)
	fmt.Printf("  %-12s %s%s%s\n", "Brand", green, d.Brand(), reset)
	fmt.Printf("  %-12s %s%s%s\n", "Model", green, d.Model(), reset)
	if d.Generation() != "" {
		fmt.Printf("  %-12s %s%s%s\n", "Generation", green, d.Generation(), reset)
	}
	if fw := d.Firmware(); fw != "" && fw != "unknown" {
		fmt.Printf("  %-12s %s%s%s\n", "Firmware", green, fw, reset)
	}
	if b := d.Battery(); b >= 0 {
		icon := batteryIcon(b)
		fmt.Printf("  %-12s %s%s %d%%%s\n", "Battery", green, icon, b, reset)
	}
	if d.Storage().Total > 0 {
		fmt.Printf("  %-12s %s%s%s\n", "Storage", green, d.Storage().String(), reset)
	}
	if s := d.Serial(); s != "" {
		fmt.Printf("  %-12s %s%s%s\n", "Serial", dim, s, reset)
	}
	fmt.Printf("  %-12s %s%s%s\n", "Path", dim, d.Path(), reset)
}

func batteryIcon(pct int) string {
	switch {
	case pct >= 90:
		return "██"
	case pct >= 70:
		return "▇▇"
	case pct >= 50:
		return "▅▅"
	case pct >= 30:
		return "▃▃"
	default:
		return "▁▁"
	}
}
