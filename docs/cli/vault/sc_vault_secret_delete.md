## sc vault secret delete

Delete Vault KV2 secrets

### Synopsis

Delete Vault KV2 secrets.

By default, the latest version of each secret is soft-deleted. Its data is no longer readable,
but it can be restored using 'sc vault secret undelete'. Older versions are left untouched.

Using --permanent, the metadata and every version of each secret are deleted instead. This can
not be undone.

Using --recursive, every path is treated as a folder and every secret below it is deleted.

Unless --force is given, the deletion has to be confirmed.

```
sc vault secret delete <path>... [flags]
```

### Examples

```
  sc vault secret delete my/app
  sc vault secret delete -r my/old-stuff
  sc vault secret delete -r --permanent my/old-stuff -f
```

### Options

```
  -f, --force       Skip the confirmation prompt
  -h, --help        help for delete
      --permanent   Delete the metadata and all versions, which can not be undone
  -r, --recursive   Delete every secret below the given folders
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

