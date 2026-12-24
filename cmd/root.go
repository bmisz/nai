/*
Copyright © 2026 BENJAMIN MISNER
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

func packageExists(app string) bool {
	err := exec.Command("nix", "eval", "--raw", "nixpkgs#"+app+".name").Run()
	return err == nil
}

var rootCmd = &cobra.Command{
	Use:   "nai",
	Short: "Add an app with one command to your Nix OS config",
	Long: `Nai is a solution for those who dont want to have to manually go into their config
and take the time to type the app they want and then save and etc. You can just use
nai to do it all at once.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}

		if !packageExists(args[0]) && !force {
			return fmt.Errorf("Package: %s not found in nixpkgs.", args[0])
		}

		data, err := os.ReadFile("/etc/nixos/configuration.nix")
		if err != nil {
			return err
		}

		lines := strings.SplitAfter(string(data), "\n")
		for i, l := range lines {
			if l == "" || !strings.Contains(l, "environment.systemPackages = with pkgs; [") {
				continue
			}

			lines = slices.Insert(lines, i+1, fmt.Sprintf("    %s\n", args[0]))
			if err := os.WriteFile("/etc/nixos/configuration.nix", []byte(strings.Join(lines, "")), 0o644); err != nil {
				return err
			}
			break
		}

		s, err := cmd.Flags().GetBool("switch")
		if err != nil {
			return err
		}
		if s {
			if err := executeCommand("nixos-rebuild switch", nil, true); err != nil {
				if err := os.WriteFile("/etc/nixos/configuration.nix", data, 0o644); err != nil {
					return err
				}
				return err
			}
		}

		return nil
	},
}

func Execute() {
	rootCmd.Version = "v0.1.4"
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("switch", "s", false, "Switches to new nixos config automatically")
	rootCmd.Flags().BoolP("force", "f", false, "Forces addition to configuration even if package isn't found in nixpkgs")
}
