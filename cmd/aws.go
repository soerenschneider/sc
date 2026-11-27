package cmd

import (
	"time"

	"github.com/spf13/cobra"
)

const (
	awsProfile = "aws-profile"
	awsRegion  = "region"

	awsDefaultTimeout = 10 * time.Second
)

var awsCmd = &cobra.Command{
	Use:   "aws",
	Short: "Interact with AWS services",
	Long: `The 'aws' command group contains subcommands for interacting with AWS services.

Credentials and region are resolved the same way the AWS CLI does. If no profile is given
and the environment does not determine the credentials, the profiles of the shared config
are offered for selection. If no region can be determined, it is prompted for.

This command itself does not perform any actions. Instead, use one of its subcommands.`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(awsCmd)

	awsCmd.PersistentFlags().StringP(awsProfile, "p", "", "AWS profile to use. If not specified, available profiles are offered for selection.")
	awsCmd.PersistentFlags().StringP(awsRegion, "r", "", "AWS region to use. If not specified, the region of the profile or key ARN is used.")
}
