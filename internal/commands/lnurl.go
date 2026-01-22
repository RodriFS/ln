package commands

import (
	"encoding/json"
	"fmt"

	"github.com/rodrifs/ln/pkg/lnurl"
	"github.com/urfave/cli/v2"
)

// LNURLCommands returns the LNURL-related CLI commands
func LNURLCommands() *cli.Command {
	return &cli.Command{
		Name:    "lnurl",
		Aliases: []string{"ln"},
		Usage:   "LNURL operations",
		Subcommands: []*cli.Command{
			{
				Name:      "decode",
				Aliases:   []string{"d"},
				Usage:     "Decode an LNURL",
				ArgsUsage: "[LNURL]",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "json",
						Aliases: []string{"j"},
						Usage:   "Output result as JSON",
					},
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Show verbose output with all details",
					},
				},
				Action: decodeLNURL,
			},
		},
	}
}

// decodeLNURL handles the lnurl decode command
func decodeLNURL(c *cli.Context) error {
	if c.NArg() == 0 {
		return cli.ShowSubcommandHelp(c)
	}

	lnurlStr := c.Args().Get(0)

	decoded, err := lnurl.Decode(lnurlStr)
	if err != nil {
		return fmt.Errorf("failed to decode LNURL: %w", err)
	}

	// Handle JSON output
	if c.Bool("json") {
		output, err := json.MarshalIndent(decoded, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(output))
		return nil
	}

	// Handle verbose output
	if c.Bool("verbose") {
		fmt.Printf("Original LNURL: %s\n", decoded.Original)
		fmt.Printf("Decoded URL:    %s\n", decoded.URL)
		fmt.Printf("Domain:         %s\n", decoded.Domain)
		fmt.Printf("Path:           %s\n", decoded.Path)
		fmt.Printf("Hash:           %s\n", decoded.Hash)
		return nil
	}

	// Default output - just the decoded URL
	fmt.Println(decoded.URL)
	return nil
}
