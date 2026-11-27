## sc aws

Interact with AWS services

### Synopsis

The 'aws' command group contains subcommands for interacting with AWS services.

Credentials and region are resolved the same way the AWS CLI does. If no profile is given
and the environment does not determine the credentials, the profiles of the shared config
are offered for selection. If no region can be determined, it is prompted for.

This command itself does not perform any actions. Instead, use one of its subcommands.

```
sc aws [flags]
```

### Options

```
  -p, --aws-profile string   AWS profile to use. If not specified, available profiles are offered for selection.
  -h, --help                 help for aws
  -r, --region string        AWS region to use. If not specified, the region of the profile or key ARN is used.
```

### Options inherited from parent commands

```
      --no-telemetry     Do not perform check for updated version
      --profile string   Profile to use
      --quiet            Only print errors
  -v, --verbose          Print debug logs
```

### SEE ALSO

* [sc](sc.md)	 - Universal Command Line Interface for soeren.cloud
* [sc aws kms](sc_aws_kms.md)	 - Use AWS KMS keys

