# Fezzibank Demo Web Application

`Fezzibank` is the demo banking frontend used by the SPIRE Envoy tutorials ([X.509](../envoy-x509), [JWT](../envoy-jwt), [OPA](../envoy-opa) and [JWT with OPA](../envoy-jwt-opa)).

It serves a single "Scrooge McBank: Customer Portal" page showing a customer's profile, balance and transactions. To build the page, it fetches three JSON documents over plain HTTP. In the tutorials, those requests go to the Envoy sidecar in the same pod, and Envoy authenticates to the backend using identities issued by SPIRE. `Fezzibank` itself knows nothing about SPIFFE.

Each section of the page is shown only if its request succeeds. When Envoy denies a request, that section is left out, and when all requests are denied, only the page title is shown.

## Configuration

The application takes the path to an [HCL](https://github.com/hashicorp/hcl) configuration file with the `-config` flag:

```hcl
port = 3000
address = ""
balanceDataPath = "http://localhost:3001/balances/balance_1"
profileDataPath = "http://localhost:3001/profiles/profile_1"
transactionDataPath = "http://localhost:3001/transactions/transaction_1"
```

| Option                | Description                                                         |
|-----------------------|---------------------------------------------------------------------|
| `port`                | Port to serve the page on.                                          |
| `address`             | Address to listen on. Empty means all addresses.                    |
| `profileDataPath`     | URL returning `{"Name": "...", "Address": "..."}`.                  |
| `balanceDataPath`     | URL returning `{"balance": 10.95}`.                                 |
| `transactionDataPath` | URL returning `{"transactions": [{"description": "...", "debit": 20}, {"description": "...", "credit": 450}]}`. |

## Building

Build the image, and optionally load it into a `kind` or `minikube` cluster:

```console
$ bash build.sh kind
```

The image is tagged `fezzibank-webapp:latest`, and the binary is installed at `/opt/fezzibank-webapp/fezzibank-webapp`.
