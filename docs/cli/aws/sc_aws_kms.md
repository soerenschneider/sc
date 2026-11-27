## sc aws kms

Use AWS KMS keys

### Synopsis

The 'kms' command group contains subcommands for interacting with the AWS Key Management Service.

This command itself does not perform any actions. Instead, use one of its subcommands.

```
sc aws kms [flags]
```

### Options

```
  -h, --help   help for kms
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

* [sc aws](sc_aws.md)	 - Interact with AWS services
* [sc aws kms encrypt](sc_aws_kms_encrypt.md)	 - Encrypt data using a KMS key

