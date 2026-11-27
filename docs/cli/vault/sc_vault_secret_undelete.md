## sc vault secret undelete

Restore soft-deleted Vault KV2 secrets

### Synopsis

Restore soft-deleted Vault KV2 secrets.

By default, the latest version of each secret is restored if it is soft-deleted. Secrets whose
latest version is not deleted are skipped. Using --version, specific versions are restored instead.

Using --recursive, every path is treated as a folder and every secret below it is restored.

Destroyed versions and permanently deleted secrets can not be restored.

```
sc vault secret undelete <path>... [flags]
```

### Examples

```
  sc vault secret undelete my/app
  sc vault secret undelete my/app --version 3
  sc vault secret undelete -r my/old-stuff
```

### Options

```
  -h, --help           help for undelete
  -r, --recursive      Restore every secret below the given folders
      --version ints   Restore these versions instead of the latest one, can be given multiple times
```

### Options inherited from parent commands

```
  -a, --address string   Vault address. If not specified, tries to read env variable VAULT_ADDR.
  -m, --mount string     Path where the KV2 secret engine is mounted (default "secret")
      --no-telemetry     Do not perform check for updated version
      --profile string   Profile to use
      --quiet            Only print errors
  -v, --verbose          Print debug logs
```

### SEE ALSO

* [sc vault secret](sc_vault_secret.md)	 - Manages the Vault KV2 secret engine

