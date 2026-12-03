# CDMAS-H

**An LLM-Assisted Framework for Dynamic Organization of Cross-Domain
Hierarchical Multi-Agent Systems**

CDMAS-H investigates dynamic organization of cross-domain hierarchical
multi-agent systems using LLM-assisted organization proposals, validation
and repair mechanisms, policy checks, and blockchain-supported governance.

This repository contains the integrated CDMAS-H implementation, including
the lifecycle-maintenance and concurrency-reliability work.

## Requirements

- Go 1.25 or later
- Hyperledger Fabric test network (for blockchain-enabled operation)
- An accessible LLM service and the model/configuration used for the
  corresponding experiment (for LLM-enabled operation)

## Setup

Clone the repository and install Go dependencies:

```bash
git clone https://github.com/hosnyabbas/cdmas-h.git
cd cdmas-h
go mod download
```

Run the automated tests and static analysis:

```bash
go test ./...
go vet ./...
```

## Configuration

Application and experiment configuration files are under `configs/`
and `experiments/`.

Fabric settings are in `configs/fabric.yaml`. The certificate root is
machine-specific and should be supplied through:

```bash
export CDMAS_H_FABRIC_CRYPTO_PATH="/path/to/fabric/peerOrganizations/org1.example.com"
```

The configured certificate, private-key directory, and TLS certificate
paths are relative to this root. Update the channel, chaincode, MSP ID,
and peer endpoint to match your Fabric network.

Keep private keys, certificates containing private credentials, wallet
contents, and local environment files out of version control.

## Repository organization

- `cmd/` — application entry points and visualization tools
- `configs/` — agent, domain, policy, scenario, and experiment settings
- `internal/` — implementation packages
- `experiments/` — experiment configurations, outputs, figures, and archives
- `paper-results/` — result files retained for paper reporting
- `results/` — additional experiment outputs and backups
- `scripts/` — helper scripts

## Experiment results

Files explicitly named `*-final-results.json` are the retained final
ablation result files. The `archive/` and `archive2/` directories contain
historical or intermediate results and should not be treated as final
paper results without checking their provenance.

The corresponding files in `paper-results/` are retained as paper-result
copies. Do not interpret duplicate copies as independent experimental runs.

Experiment reproduction requires the relevant configuration, software
dependencies, LLM service/model, and Fabric environment. Consult the
experiment configuration files and accompanying project reports.

## Project documentation

The lifecycle/concurrency implementation and validation notes are
provided in:

- `LIFECYCLE_CONCURRENCY_README.md`
- `Lifecycle_Maintenance_Implementation_and_Validation_Report.md`

## Citation

Citation metadata is provided in `CITATION.cff`. Please cite the associated
research publication when using this implementation in academic work.

## License

This project is distributed under the MIT License. See `LICENSE`.
