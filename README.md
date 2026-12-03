# CDMAS-H

**An LLM-Assisted Framework for Dynamic Organization of Cross-Domain
Hierarchical Multi-Agent Systems**

CDMAS-H investigates dynamic organization of cross-domain hierarchical
multi-agent systems using LLM-assisted organization proposals,
validation and repair mechanisms, policy checks, and
blockchain-supported governance.

This repository contains the integrated CDMAS-H research implementation,
including lifecycle-maintenance and concurrency-reliability
capabilities.

## Research status

CDMAS-H is a research implementation intended for experimentation,
evaluation, and further development. It should not be interpreted as a
production-ready deployment or a guarantee of operational suitability in
safety-critical environments.

The repository preserves implementation artifacts, experiment
configurations, results, and supporting documentation to facilitate
inspection and reproducibility.

## Requirements

-   Go 1.25 or later
-   Hyperledger Fabric test network (for blockchain-enabled operation)
-   An accessible LLM service and the model/configuration used for the
    corresponding experiment (for LLM-enabled operation)

## Setup

Clone the repository and install Go dependencies:

``` bash
git clone https://github.com/hosnyabbas/cdmas-h.git
cd cdmas-h
go mod download
```

Run the automated tests and static analysis:

``` bash
go test ./...
go vet ./...
```

## Configuration

Application and experiment configuration files are under `configs/` and
`experiments/`.

Fabric settings are in `configs/fabric.yaml`. The certificate root is
machine-specific and should be supplied through:

``` bash
export CDMAS_H_FABRIC_CRYPTO_PATH="/path/to/fabric/peerOrganizations/org1.example.com"
```

The configured certificate, private-key directory, and TLS certificate
paths are relative to this root. Update the channel, chaincode, MSP ID,
and peer endpoint to match your Fabric network.

Keep private keys, certificates containing private credentials, wallet
contents, and local environment files out of version control.

## Repository organization

-   `cmd/` --- application entry points and visualization tools
-   `configs/` --- agent, domain, policy, scenario, and experiment
    settings
-   `internal/` --- implementation packages
-   `experiments/` --- experiment configurations, outputs, figures, and
    archives
-   `paper-results/` --- result files retained for paper reporting
-   `results/` --- additional experiment outputs and backups
-   `scripts/` --- helper scripts

## Experiment results and reproducibility

Files explicitly named `*-final-results.json` are the retained final
ablation result files.

The `archive/` and `archive2/` directories contain historical or
intermediate experiment outputs. These are retained for traceability and
must not be treated as final paper results without checking their
provenance.

Corresponding files in `paper-results/` are retained as paper-result
copies. Duplicate copies do not represent independent experimental runs
and must not be counted as additional observations.

Reproducing an experiment requires the relevant configuration, software
dependencies, LLM service and model, and Fabric environment. Consult the
experiment configuration files and accompanying project reports.
Differences in software versions, model availability, configuration, and
execution environment may affect results.

## Project documentation

The lifecycle/concurrency implementation and validation notes are
provided in:

-   `LIFECYCLE_CONCURRENCY_README.md`
-   `Lifecycle_Maintenance_Implementation_and_Validation_Report.md`

## Citation

Citation metadata is provided in `CITATION.cff`. The associated research
manuscript is undergoing revision. Please cite the research publication
when its final bibliographic details become available.

## License

This project is distributed under the MIT License. See `LICENSE`.
