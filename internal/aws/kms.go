package aws

import (
	"context"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/kms"
)

// awsManagedAliasPrefix is the prefix of the aliases of keys managed by AWS services.
const awsManagedAliasPrefix = "alias/aws/"

// KmsKey is a KMS key along with the aliases pointing to it.
type KmsKey struct {
	ID      string
	Arn     string
	Aliases []string
}

// Label returns a human-readable description of the key.
func (k KmsKey) Label() string {
	if len(k.Aliases) == 0 {
		return k.ID
	}
	return strings.Join(k.Aliases, ", ") + " (" + k.ID + ")"
}

type KmsClient struct {
	client *kms.Client
}

func NewKmsClient(cfg aws.Config) *KmsClient {
	return &KmsClient{client: kms.NewFromConfig(cfg)}
}

// ListKeys returns the customer managed keys sorted by their label. Keys managed by AWS services
// are omitted, as they are not meant to be used directly.
func (c *KmsClient) ListKeys(ctx context.Context) ([]KmsKey, error) {
	aliases := map[string][]string{}
	aliasPaginator := kms.NewListAliasesPaginator(c.client, &kms.ListAliasesInput{})
	for aliasPaginator.HasMorePages() {
		page, err := aliasPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, alias := range page.Aliases {
			if alias.TargetKeyId != nil {
				aliases[*alias.TargetKeyId] = append(aliases[*alias.TargetKeyId], aws.ToString(alias.AliasName))
			}
		}
	}

	var keys []KmsKey
	keyPaginator := kms.NewListKeysPaginator(c.client, &kms.ListKeysInput{})
	for keyPaginator.HasMorePages() {
		page, err := keyPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, entry := range page.Keys {
			key := KmsKey{
				ID:      aws.ToString(entry.KeyId),
				Arn:     aws.ToString(entry.KeyArn),
				Aliases: aliases[aws.ToString(entry.KeyId)],
			}
			if isAwsManaged(key) {
				continue
			}
			slices.Sort(key.Aliases)
			keys = append(keys, key)
		}
	}

	slices.SortFunc(keys, func(a, b KmsKey) int {
		return strings.Compare(a.Label(), b.Label())
	})
	return keys, nil
}

func isAwsManaged(key KmsKey) bool {
	return len(key.Aliases) > 0 && !slices.ContainsFunc(key.Aliases, func(alias string) bool {
		return !strings.HasPrefix(alias, awsManagedAliasPrefix)
	})
}

// Encrypt encrypts the plaintext using the given key, which may be a key id, key ARN, alias name
// or alias ARN, and returns the ciphertext blob.
func (c *KmsClient) Encrypt(ctx context.Context, keyID string, plaintext []byte, encryptionContext map[string]string) ([]byte, error) {
	out, err := c.client.Encrypt(ctx, &kms.EncryptInput{
		KeyId:             aws.String(keyID),
		Plaintext:         plaintext,
		EncryptionContext: encryptionContext,
	})
	if err != nil {
		return nil, err
	}
	return out.CiphertextBlob, nil
}

// RegionFromKeyID returns the region of the given key if it is passed as an ARN.
func RegionFromKeyID(keyID string) string {
	parsed, err := arn.Parse(keyID)
	if err != nil {
		return ""
	}
	return parsed.Region
}
