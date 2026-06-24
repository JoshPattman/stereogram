package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	Execute()
}

var rootCmd = &cobra.Command{
	Use:   "stereogram",
	Short: "stereogram is a tool for generating autostereograms",
	Long:  "stereogram is a tool for generating autostereograms (3d optical illusions) from various types of color and depth map (both images and generated)",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal: '%s'\n", err.Error())
		os.Exit(1)
	}
}
