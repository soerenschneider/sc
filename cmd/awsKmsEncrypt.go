package cmd

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/sc/internal/aws"
	"github.com/soerenschneider/sc/internal/tui"
	"github.com/soerenschneider/sc/pkg"
	"github.com/spf13/cobra"
)

const (
	awsKmsKey     = "key"
	awsKmsContext = "context"
	awsKmsInput   = "input"
	awsKmsOutput  = "output"
)

var awsRegionSuggestions = []string{
	"eu-central-1", "eu-central-2", "eu-west-1", "eu-west-2", "eu-west-3", "eu-north-1", "eu-south-1",
	"us-east-1", "us-east-2", "us-west-1", "us-west-2",
	"ap-northeast-1", "ap-southeast-1", "ap-southeast-2", "ap-south-1",
}

var awsKmsEncryptCmd = &cobra.Command{
	Use:     "encrypt",
	Aliases: []string{"enc"},
	Short:   "Encrypt data using a KMS key",
	Long: `Encrypts data using an AWS KMS key and prints the resulting base64-encoded ciphertext blob.

The plaintext is read from the file given by --input ('-' for stdin). If no input file is
given and data is piped to stdin, stdin is read. Otherwise, the plaintext is prompted for
interactively.

Profile, region and key may be passed as flags. Anything that is not passed is discovered and
offered for selection, falling back to free-form input if discovery is not possible. The key
may be given as key id, key ARN, alias name (alias/my-key) or alias ARN.

Examples:
  sc aws kms encrypt
  sc aws kms encrypt -p prod -r eu-central-1 -k alias/my-key -i secret.txt
  echo -n "hunter2" | sc aws kms encrypt -k arn:aws:kms:eu-central-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab
  sc aws kms encrypt -k alias/my-key -c purpose=backup -c env=prod`,
	Run: func(cmd *cobra.Command, args []string) {
		profile := pkg.GetString(cmd, awsProfile)
		region := pkg.GetString(cmd, awsRegion)
		keyID := pkg.GetString(cmd, awsKmsKey)
		inputFile := pkg.GetString(cmd, awsKmsInput)
		outputFile := pkg.GetString(cmd, awsKmsOutput)
		encryptionContext, err := cmd.Flags().GetStringToString(awsKmsContext)
		if err != nil {
			log.Fatal().Err(err).Msg("could not read encryption context")
		}

		plaintext, err := readTransitInput(inputFile, func() string {
			return tui.ReadSensitiveInput("Enter plaintext")
		})
		if err != nil {
			log.Fatal().Err(err).Msg("could not read plaintext")
		}

		client := mustBuildKmsClient(cmd.Context(), profile, region, keyID)

		if keyID == "" {
			keyID = promptKmsKey(cmd.Context(), client)
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), awsDefaultTimeout)
		defer cancel()

		var ciphertextBlob []byte
		title := fmt.Sprintf("Encrypting data using key %q...", keyID)
		if err := tui.RunWithSpinner(ctx, title, func(ctx context.Context) error {
			var err error
			ciphertextBlob, err = client.Encrypt(ctx, keyID, plaintext, encryptionContext)
			return err
		}); err != nil {
			log.Fatal().Err(err).Msg("could not encrypt data")
		}

		ciphertext := base64.StdEncoding.EncodeToString(ciphertextBlob)
		if outputFile != "" {
			if err := os.WriteFile(pkg.GetExpandedFile(outputFile), []byte(ciphertext+"\n"), 0600); err != nil {
				log.Fatal().Err(err).Msg("could not write ciphertext")
			}
			log.Info().Msgf("Ciphertext written to %q", outputFile)
			return
		}

		fmt.Println(ciphertext)
	},
}

// mustBuildKmsClient builds a KMS client, asking for the profile and region if they can not be determined.
// If the key is given as ARN, its region is used unless a region is given explicitly.
func mustBuildKmsClient(ctx context.Context, profile, region, keyID string) *aws.KmsClient {
	if profile == "" && !aws.HasEnvCredentialsOrProfile() {
		profile = promptAwsProfile()
	}

	if region == "" {
		region = aws.RegionFromKeyID(keyID)
	}

	cfg, err := aws.LoadConfig(ctx, profile, region)
	if err != nil {
		log.Fatal().Err(err).Msg("could not load AWS config")
	}

	if cfg.Region == "" {
		cfg.Region = tui.ReadInput("Enter AWS region", awsRegionSuggestions)
	}

	return aws.NewKmsClient(cfg)
}

// promptAwsProfile offers a selection of the profiles of the shared config. If there are no profiles,
// an empty string is returned so the default credential chain is used.
func promptAwsProfile() string {
	profiles, err := aws.ListProfiles()
	if err != nil {
		log.Warn().Err(err).Msg("could not list AWS profiles, using default credential chain")
		return ""
	}
	if len(profiles) == 0 {
		return ""
	}
	return tui.SelectOrReadInput("AWS profile", profiles, nil)
}

// promptKmsKey offers a selection of the customer managed KMS keys and falls back to free-form input
// if the keys can not be listed.
func promptKmsKey(ctx context.Context, client *aws.KmsClient) string {
	ctx, cancel := context.WithTimeout(ctx, awsDefaultTimeout)
	defer cancel()

	keys, err := tui.LoadWithSpinner(ctx, "Loading KMS keys...", client.ListKeys)
	if err != nil {
		log.Warn().Err(err).Msg("could not list KMS keys, falling back to manual input")
	}

	switch len(keys) {
	case 0:
		return tui.ReadInput("Enter KMS key id, ARN or alias", nil)
	case 1:
		log.Info().Msgf("Using only available KMS key %q", keys[0].Label())
		return keys[0].Arn
	default:
		labels := make([]string, len(keys))
		values := make([]string, len(keys))
		for i, key := range keys {
			labels[i] = key.Label()
			values[i] = key.Arn
		}
		return tui.SelectLabeledInput("Select KMS key", labels, values)
	}
}

func init() {
	awsKmsCmd.AddCommand(awsKmsEncryptCmd)

	awsKmsEncryptCmd.Flags().StringP(awsKmsKey, "k", "", "KMS key id, key ARN, alias name or alias ARN. If not specified, available keys are discovered.")
	awsKmsEncryptCmd.Flags().StringToStringP(awsKmsContext, "c", nil, "Encryption context as key=value pairs, required for decryption if given")
	awsKmsEncryptCmd.Flags().StringP(awsKmsInput, "i", "", "File to read the plaintext from, '-' for stdin. If not specified, reads piped stdin or prompts.")
	awsKmsEncryptCmd.Flags().StringP(awsKmsOutput, "o", "", "File to write the ciphertext to. If not specified, prints to stdout.")
}
