# CDMAS-H Software Environment

## Observed environment

The following versions were reported by the project owner's machine during archival preparation:

| Component | Observed version or setting |
|---|---|
| Operating system | Linux, `amd64` |
| Go runtime | `go1.26.4 linux/amd64` |
| Go module directive | `go 1.25.0` |
| Ollama | `0.32.3` |
| Docker | `28.1.1`, build `4eba377` |
| LLM model recorded in final result files | `qwen2.5:3b` |
| Hyperledger Fabric client dependency | `github.com/hyperledger/fabric-gateway v1.12.0` |
| gRPC dependency | `google.golang.org/grpc v1.82.1` |

The result records identify the model as `qwen2.5:3b`. The exact model blob digest, quantization, Ollama runtime configuration, host hardware, and complete environment snapshot were not established by the inspection shown here. These should not be inferred.

## Go dependencies

The module is `github.com/hosnyabbas/cdmas-h`. The inspected `go.mod` declares Go `1.25.0` and includes, among others:

- `gopkg.in/yaml.v3 v3.0.1`
- `github.com/google/uuid v1.6.0`
- `github.com/gorilla/websocket v1.5.3`
- `github.com/hyperledger/fabric-gateway v1.12.0`
- `gonum.org/v1/plot v0.17.0`
- `google.golang.org/grpc v1.82.1`

The complete dependency list is maintained in `go.mod` and `go.sum`. Use those files as the authoritative dependency specification.

## Fabric configuration observed

The inspected `configs/fabric.yaml` contains:

- Fabric integration enabled
- Channel: `mychannel`
- Chaincode: `cdhmas`
- MSP ID: `Org1MSP`
- Peer endpoint: `localhost:7051`
- Certificate, private-key directory, and TLS certificate paths relative to a configured crypto root

The configured `cryptoPath` was empty in the inspected file. The repository's README describes supplying the machine-specific root through `CDMAS_H_FABRIC_CRYPTO_PATH`. Fabric certificates, private keys, wallets, and local credentials must be provisioned securely and must not be copied into this archive.

The environment scripts assume a local Fabric test network under `$HOME/fabric-samples`, with Org1 and Org2 peer configuration. Those assumptions are machine-specific.

## Configuration files identified

The repository inventory identified:

- `configs/agents.yaml`
- `configs/domains.yaml`
- `configs/experiment-controlled-qwen2.5-3b.yaml`
- `configs/experiment-tre-backup.yaml`
- `configs/experiment.yaml`
- `configs/fabric.yaml`
- `configs/policies.yaml`
- `configs/scenarios.yaml`
- `experiments/campaign.yaml`
- `experiments/campaign-llm-only.yaml`

Check the selected configuration and its referenced campaign file before running any experiment. Do not assume that a file with `backup` in its name represents the final campaign.

## Security and portability

Do not publish private keys, certificates containing private credentials, wallet files, tokens, passwords, or local environment files. Replace machine-specific paths and endpoints with values appropriate to the target environment.

A successful installation on another machine is not guaranteed by the version list alone. Docker images, Fabric binaries and samples, chaincode deployment, LLM availability, model artifacts, and host resources are additional environment dependencies.
