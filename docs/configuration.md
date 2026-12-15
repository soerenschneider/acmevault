# Configuration

Acmevault is configured using a YAML file, passed via `-config <path>` or the environment variable `ACMEVAULT_CONFIG_FILE`.
Every option can be overridden by an environment variable, see the reference below.

## Configuration example
```yaml
email: my@email.tld
acmeUrl: https://acme-staging-v02.api.letsencrypt.org/directory
intervalSeconds: 43200
metricsAddr: 127.0.0.1:9112
keyType: rsa4096
domains:
  - domain: domain1.tld
    sans:
      - domain3.tld
      - domain4.tld
  - domain: domain2.tld
    keyType: ec384
vault:
  addr: https://vault:8200
  authMethod: approle
  roleId: my-role-id
  secretIdFile: /run/secrets/acmevault-secret-id
  pathPrefix: preprod
  kv2MountPath: secret
  awsMountPath: aws
  awsRole: acmevault
```

## Configuration reference

### General

| Keyword              | Environment variable                | Description                                                                                                  | Default                                          | Mandatory |
|----------------------|-------------------------------------|--------------------------------------------------------------------------------------------------------------|--------------------------------------------------|-----------|
| email                | ACMEVAULT_ACME_EMAIL                | Email address used to register the ACME account                                                              |                                                  | Y         |
| acmeUrl              | ACMEVAULT_ACME_URL                  | ACME directory URL. Either Let's Encrypt production or `https://acme-staging-v02.api.letsencrypt.org/directory` | https://acme-v02.api.letsencrypt.org/directory   | N         |
| acmeCustomDnsServers | ACMEVAULT_ACME_CUSTOM_DNS_SERVERS   | List of IP addresses of recursive nameservers used to check DNS01 challenge propagation                      |                                                  | N         |
| acmeDnsProvider      | ACMEVAULT_ACME_DNS_PROVIDER         | Currently ignored, Route53 is always used                                                                    |                                                  | N         |
| intervalSeconds      | ACMEVAULT_INTERVAL_SECONDS          | Interval between checks of all certificates, between 3600 and 86400                                          | 43200                                            | N         |
| metricsAddr          | ACMEVAULT_METRICS_ADDR              | Address to serve Prometheus metrics on (`/metrics`). Set to an empty string to disable                       | 127.0.0.1:9112                                   | N         |
| keyType              | ACMEVAULT_KEY_TYPE                  | Private key type for all certificates, one of `rsa4096`, `rsa8192`, `ec384`, see [Key types](#key-types)            | rsa4096                                          | N         |
| verbose              | ACMEVAULT_VERBOSE                   | Enable debug logging                                                                                         | false                                            | N         |
| domains              |                                     | List of certificates to issue, see [Domains](#domains)                                                       |                                                  | Y         |
| vault                |                                     | Vault configuration, see [Vault](#vault)                                                                     |                                                  | Y         |

### Domains

| Keyword | Description                                         | Example                      | Mandatory |
|---------|-----------------------------------------------------|------------------------------|-----------|
| domain  | FQDN of the certificate's common name               | domain1.tld                  | Y         |
| sans    | List of FQDNs to add as Subject Alternative Names   | [domain3.tld, domain4.tld]   | N         |
| keyType | Private key type of this certificate, overrides the global `keyType` | ec384       | N         |

### Key types

| Key type  | Description               |
|-----------|---------------------------|
| `rsa4096` | RSA, 4096 bits (default)  |
| `rsa8192` | RSA, 8192 bits            |
| `ec384`   | ECDSA, curve P-384        |

Insecure key types (RSA with less than 4096 bits, EC with 256 bits or less) are not supported. A new private key is
generated for every issued or renewed certificate, so a changed key type takes effect with the next renewal.

### Vault

| Keyword          | Environment variable                     | Description                                                                                                                    | Default                                   | Mandatory                  |
|------------------|------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------|----------------------------|
| addr             | ACMEVAULT_VAULT_ADDR                     | Address of Vault                                                                                                               | value of `VAULT_ADDR`                     | Y                          |
| authMethod       | ACMEVAULT_VAULT_AUTH_METHOD              | One of `token`, `approle`, `kubernetes`, `implicit` (reads the token from `~/.vault-token`)                                    |                                           | Y                          |
| token            | ACMEVAULT_VAULT_TOKEN                    | Vault token                                                                                                                    | value of `VAULT_TOKEN`                    | if authMethod is `token`   |
| roleId           | ACMEVAULT_VAULT_APPROLE_ROLE_ID          | [AppRole](https://developer.hashicorp.com/vault/docs/auth/approle) role id, the AppRole auth method must be mounted at `approle` |                                           | if authMethod is `approle` |
| secretId         | ACMEVAULT_VAULT_APPROLE_SECRET_ID        | AppRole secret id. Mutually exclusive with `secretIdFile`                                                                      |                                           | if authMethod is `approle` |
| secretIdFile     | ACMEVAULT_VAULT_APPROLE_SECRET_ID_FILE   | File to read the AppRole secret id from. Mutually exclusive with `secretId`                                                    |                                           | if authMethod is `approle` |
| k8sRoleId        | ACMEVAULT_VAULT_K8S_ROLE_ID              | Role of the [Kubernetes auth method](https://developer.hashicorp.com/vault/docs/auth/kubernetes)                               |                                           | if authMethod is `kubernetes` |
| k8sMountPath     | ACMEVAULT_VAULT_K8S_MOUNT                | Mount path of the Kubernetes auth method                                                                                       | kubernetes                                | N                          |
| pathPrefix       | ACMEVAULT_VAULT_PATH_PREFIX              | Prefix for all data written to the K/V store, allows running multiple instances. Must not start or end with `/`                | host of `acmeUrl`, e.g. acme-v02.api.letsencrypt.org | N               |
| domainPathFormat | ACMEVAULT_VAULT_DOMAIN_PATH_FORMAT       | `fmt` format string to build the per-domain path segment, must contain `%`, e.g. `cert-%s`                                     | domain as is                              | N                          |
| kv2MountPath     | ACMEVAULT_VAULT_KV2_MOUNT                | Mount path of the K/V version 2 secrets engine                                                                                 | secret                                    | Y                          |
| awsMountPath     | ACMEVAULT_VAULT_AWS_MOUNT                | Mount path of the AWS secrets engine                                                                                           | aws                                       | Y                          |
| awsRole          | ACMEVAULT_VAULT_AWS_ROLE                 | Role of the AWS secrets engine to request Route53 credentials from                                                             | acmevault                                 | Y                          |
| skipWritePermissionCheck | ACMEVAULT_VAULT_SKIP_WRITE_PERMISSION_CHECK | Skip checking via `sys/capabilities-self` whether certificates can be written before requesting them, see [Write permission check](vault.md#write-permission-check) | false                     | N                          |

See [Vault setup](vault.md) for the required Vault configuration and the layout of the stored data.
