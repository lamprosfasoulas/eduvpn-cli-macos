package cmd

import (
	"github.com/lamprosfasoulas/eduvpn-cli-macos/internal/handlers"
	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var renewCmd = &cobra.Command{
	Use:   "renew",
	Short: "renew the eduVPN tunnel session",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := handlers.NewClient()
		if err != nil {
			return err
		}
		defer client.Cancel()
		return client.Renew()
	},
}

func init() {
	rootCmd.AddCommand(renewCmd)
}
