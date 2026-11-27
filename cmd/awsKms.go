package cmd

import (
	"github.com/spf13/cobra"
)

var awsKmsCmd = &cobra.Command{
	Use:   "kms",
	Short: "Use AWS KMS keys",
	Long: `The 'kms' command group contains subcommands for interacting with the AWS Key Management Service.

This command itself does not perform any actions. Instead, use one of its subcommands.`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	awsCmd.AddCommand(awsKmsCmd)
}
