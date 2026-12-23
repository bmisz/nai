/*
Copyright © 2026 BENJAMIN MISNER
*/
package cmd

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "nixappinserter",
	Short: "Add an app with one command",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile("/etc/nixos/configuration.nix")
		if err != nil {
			return err
		}

		lines := strings.SplitAfter(string(data), "\n")
		for i, l := range lines {
			if l == "" || !strings.Contains(l, "environment.systemPackages = with pkgs; [") {
				continue
			}

			lines = slices.Insert(lines, i+1, fmt.Sprintf("\t\t%s\n", args[0]))
			if err := os.WriteFile("/etc/nixos/configuration.nix", []byte(strings.Join(lines, "")), 0o644); err != nil {
				return err
			}
		}

		s, err := cmd.Flags().GetBool("switch")
		if err != nil {
			return err
		}
		if s {
			if err := executeCommand("nixos-rebuild switch", nil); err != nil {
				return err
			}
		}

		return nil
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("switch", "s", false, "Switches to new nixos config automatically")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
