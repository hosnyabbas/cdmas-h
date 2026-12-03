# CDMAS-H Known Limitations and Reproducibility Caveats

This document records limitations established or left unresolved by the archival inspection. It is intended to prevent the research archive from overstating the available evidence.

## 1. No independent reproduction performed

The archival preparation inspected existing source, configuration, and result files. It did not rerun campaigns, independently reproduce the published metrics, or execute the full Fabric/LLM stack.

## 2. Campaign configuration association

`configs/experiment.yaml` identifies the TRE final campaign but references `experiments/campaign.yaml`, whose declared campaign name is `cdmas-h-baseline`. The exact historical invocation and configuration resolution for the final TRE campaign remain to be verified.

## 3. Unequal scenario counts

Each final campaign contains 30 records, but the scenario counts are unequal:

- LLM-only: S1=12, S2=4, S3=6, S4=8.
- LLM+TRE: S1=11, S2=5, S3=8, S4=6.

Although the campaign YAML files specify 30 repetitions and `random_scenarios: false`, the reason for the observed distribution was not established. Do not describe the dataset as 30 repetitions per scenario.

## 4. Metric definitions require explicit documentation

The CSV reports success rate, repair rate, first-pass acceptance, and average repairs. These values should be reconciled against the raw records and the manuscript's formal metric definitions.

In particular, distinguish:
- a model-generation retry,
- a TRE repair attempt,
- a successfully repaired proposal,
- first-pass acceptance,
- final task success.

The labels alone do not establish their operational definitions.

## 5. Model identity is incomplete

The raw records identify `qwen2.5:3b`, and the inspected environment reports Ollama `0.32.3`. The exact model digest, quantization, model-file checksum, and all runtime settings for the historical campaigns were not established in this inspection.

## 6. Environment is machine-specific

The Fabric scripts assume a local `$HOME/fabric-samples` installation, fixed peer ports, and particular certificate paths. A new environment must configure Fabric independently and securely.

The inspected machine reported Go `1.26.4`, while `go.mod` declares Go `1.25.0`. The exact runtime patch version used for the final experiments was not independently verified.

## 7. Blockchain execution evidence needs record-level interpretation

The first records inspected showed zero blockchain latency and empty transaction identifiers. This alone does not establish whether all records bypassed Fabric, whether governance was conditionally invoked, or whether other records contain successful transactions. Claims about blockchain participation should be supported by a complete record-level audit and corresponding Fabric logs.

## 8. Historical artifacts are not final observations

The repository contains historical, intermediate, backup, and runtime outputs under `experiments/archive/`, `experiments/archive2/`, and other paths. These must not be pooled with the retained final result files without a documented protocol and provenance justification.

## 9. Paper-result copies are duplicates

The paper-result copies have the same SHA-256 hashes as the corresponding final experiment files. They are not additional observations.

## 10. Release tag and current main differ

The `v1.0.0` tag points to commit `118be7ad1e97054263435d6678499d0a328f554e`. The revised README was committed later on `main` as `caddaaf5502272a71a01f2d27bed1989c2d764bc`. The tag remains unchanged.

## 11. Citation metadata is preliminary

`CITATION.cff` identifies the software, author, repository, and MIT license. It does not yet contain a publication DOI or final bibliographic metadata. Add those only after the associated publication details are confirmed.

## 12. Operational suitability

The README characterizes CDMAS-H as a research implementation. The archive does not establish production readiness or suitability for safety-critical deployment.

## Final LLM-only dataset provenance

The retained final LLM-only dataset cannot be conclusively associated with its exact execution-time configuration and command. Source inspection establishes a no-repair execution path, and a separate archived dataset is consistent with that path, but the exact provenance of the retained final dataset remains unresolved.

The campaign label should therefore not be interpreted as evidence that validation, policy checks, blockchain governance, and hierarchy application were disabled.

## Blockchain transaction coverage

The inspected final records contain transaction identifiers and nonzero blockchain latency in 13 of 30 LLM-only records and 25 of 30 LLM+TRE records. The remaining records have empty transaction identifiers and zero blockchain latency. These counts describe recorded transaction coverage, not independently verified ledger commitment. Corresponding Fabric execution or ledger evidence would be required to establish successful commitment.

## 13. Security considerations

CDMAS-H is provided as a research archive for academic study and reproducibility. It is not intended for production deployment or use in security-sensitive environments. The archived implementation uses Go and third-party dependencies for which known vulnerability advisories have been reported. Dependency versions are retained to preserve the documented research environment. Users intending to adapt or deploy the software should independently review the advisories and update the relevant toolchain and dependencies before deployment.
