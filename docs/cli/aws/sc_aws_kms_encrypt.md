## sc aws kms encrypt

Encrypt data using a KMS key

### Synopsis

Encrypts data using an AWS KMS key and prints the resulting base64-encoded ciphertext blob.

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
  sc aws kms encrypt -k alias/my-key -c purpose=backup -c env=prod

```
sc aws kms encrypt [flags]
```

### Options

```
  -c, --context stringToString   Encryption context as key=value pairs, required for decryption if given (default [])
  -h, --help                     help for encrypt
  -i, --input string             File to read the plaintext from, '-' for stdin. If not specified, reads piped stdin or prompts.
  -k, --key string               KMS key id, key ARN, alias name or alias ARN. If not specified, available keys are discovered.
  -o, --output string            File to write the ciphertext to. If not specified, prints to stdout.
```

### Options inherited from parent commands

```
  -p, --aws-profile string   AWS profile to use. If not specified, available profiles are offered for selection.
      --no-telemetry         Do not perform check for updated version
      --profile string       Profile to use
      --quiet                Only print errors
  -r, --region string        AWS region to use. If not specified, the region of the profile or key ARN is used.
  -v, --verbose              Print debug logs
```

### SEE ALSO

* [sc aws kms](sc_aws_kms.md)	 - Use AWS KMS keys

