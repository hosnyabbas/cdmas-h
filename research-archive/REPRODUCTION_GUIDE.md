# CDMAS-H Reproduction Guide

## Purpose and status

This guide describes the repository components and environment dependencies identified during archival preparation. It is not a claim that the final experiments have been independently reproduced.

The retained final ablation outputs are evidence artifacts. Reproducing them requires resolving the configuration association and execution details described below.

## 1. Obtain the repository

The repository is private. A user must have GitHub access.

```bash
git clone https://github.com/hosnyabbas/cdmas-h.git
cd cdmas-h
```

To inspect the immutable tagged release:

```bash
git checkout v1.0.0
```

The later README clarification is on `main`, after the `v1.0.0` tag. The release tag itself should not be moved.

## 2. Install Go dependencies

Use a Go version compatible with the `go 1.25.0` directive in `go.mod`.

```bash
go version
go mod download
```

The observed development machine reported Go `1.26.4`. The exact Go patch version used for the historical final campaigns has not been independently established.

## 3. Configure the LLM service

The final JSON records identify `qwen2.5:3b`.

The inspected environment reported Ollama `0.32.3`. Confirm that the intended model is available locally before running LLM-enabled workflows. The exact model digest and quantization used for the historical campaign were not captured in the inspected evidence.

Do not assume that pulling the current model tag reproduces the historical model bytes.

## 4. Configure Hyperledger Fabric

The inspected Fabric configuration specifies:

- Channel: `mychannel`
- Chaincode: `cdhmas`
- MSP ID: `Org1MSP`
- Peer endpoint: `localhost:7051`

The helper scripts expect a Fabric test network under `$HOME/fabric-samples`. Fabric binaries, network configuration, certificates, chaincode deployment, and credentials must be installed and configured separately.

Set the crypto root according to the current README and local environment. Never place private keys or credentials in version control or this archive.

The Fabric-enabled path requires a running network and committed chaincode. The result records show zero blockchain latency and empty transaction identifiers in the first records inspected; do not assume every final campaign exercised successful blockchain transactions without examining all records and execution logs.

## 5. Inspect campaign configuration before execution

Relevant files include:

- `configs/experiment.yaml`
- `configs/experiment-controlled-qwen2.5-3b.yaml`
- `configs/experiment-tre-backup.yaml`
- `experiments/campaign.yaml`
- `experiments/campaign-llm-only.yaml`

Important unresolved issue: `configs/experiment.yaml` names the TRE final campaign but points to `experiments/campaign.yaml`, whose internal campaign name is `cdmas-h-baseline`. The exact final TRE invocation and configuration provenance must be recovered before treating a newly run campaign as a faithful reproduction.

The two final JSON files contain 30 records each, but the scenario distribution is unequal. Do not reinterpret this as 30 repetitions for each of four scenarios.

## 6. Source entry points and helper scripts

The source inspection identified `cmd/planner/main.go` as the planner entry point and `internal/experiment/campaign.go` as the campaign implementation. The following helper scripts are present:

- `scripts/start-cdhmas.sh`
- `scripts/fabric-org1-env.sh`
- `scripts/fabric-org2-env.sh`

The startup script assumes the local Fabric samples directory and gives example commands for starting the event gateway, visualizer, and planner. These commands use paths from the original development machine and may need adjustment.

Before launching a new experiment, inspect the current planner flags, configuration loading logic, and campaign execution path in the checked-out commit. The exact historical command line for each final campaign has not been established by the evidence collected for this archive.

## 7. Verify retained result artifacts

From the repository root:

```bash
sha256sum \
  experiments/ablation-qwen2.5-3b-llm-only-final-results.json \
  experiments/ablation-qwen2.5-3b-tre-final-results.json \
  paper-results/ablation-qwen2.5-3b-llm-only-final-results.json \
  paper-results/ablation-qwen2.5-3b-tre-final-results.json
```

Expected SHA-256 values at archival inspection:

```text
b2d7dbff3d39234ab6a4ed45f2e324e3cceafa198bf0834cbf65eecac58e2e4e  experiments/ablation-qwen2.5-3b-llm-only-final-results.json
3a9a3eb92b80ff5cc573b951244a56d4ce65ff18c2e0ffa7b7836cfa6ab61097  experiments/ablation-qwen2.5-3b-tre-final-results.json
b2d7dbff3d39234ab6a4ed45f2e324e3cceafa198bf0834cbf65eecac58e2e4e  paper-results/ablation-qwen2.5-3b-llm-only-final-results.json
3a9a3eb92b80ff5cc573b951244a56d4ce65ff18c2e0ffa7b7836cfa6ab61097  paper-results/ablation-qwen2.5-3b-tre-final-results.json
```

The duplicate hashes confirm file identity, not independent runs.

## 8. Tests and static checks

The README documents these checks:

```bash
go test ./...
go vet ./...
```

No test execution is claimed by this archival package. Run them separately in a suitable environment and record the exact commit, environment, command, date, and result if test evidence is needed.

## 9. Reproduction record to complete for any new run

For each reproduction, record at minimum:

- Git commit SHA and tag
- Go version and operating system
- Docker version and Fabric network/sample version
- Fabric channel, chaincode version, peer endpoints, and deployment state
- Ollama version, exact model digest/quantization, and relevant model settings
- Exact configuration files and their checksums
- Exact command line and environment variables (excluding secret values)
- Scenario selection, repetition count, seed or randomization controls
- Start/end timestamps and run identifiers
- Raw output files and SHA-256 checksums
- Any failures, retries, manual interventions, or deviations

Do not overwrite the retained final outputs when conducting a new reproduction.
