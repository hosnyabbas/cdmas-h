# CDMAS-H Experiment Provenance

## Retained final ablation outputs

The repository identifies the following top-level JSON files as retained final ablation outputs:

1. `experiments/ablation-qwen2.5-3b-llm-only-final-results.json`
2. `experiments/ablation-qwen2.5-3b-tre-final-results.json`

Each file contains 30 records. All records identify `qwen2.5:3b` as the LLM model.

The corresponding files under `paper-results/` have identical SHA-256 hashes to the files under `experiments/`. They are copies for paper reporting and must not be counted as additional runs.

## Observed record counts

| Campaign | Records | Successes | Failures | Success rate |
|---|---:|---:|---:|---:|
| LLM-only (`ablation-qwen2.5-3b-llm-only-final`) | 30 | 13 | 17 | 43.33% |
| LLM+TRE (`ablation-qwen2.5-3b-tre-final`) | 30 | 25 | 5 | 83.33% |

The result files contain scenario identifiers S1–S4. The observed distributions are not balanced:

| Scenario | LLM-only records | LLM+TRE records |
|---|---:|---:|
| S1 | 12 | 11 |
| S2 | 4 | 5 |
| S3 | 6 | 8 |
| S4 | 8 | 6 |

The campaign YAML files specify 30 repetitions and `random_scenarios: false`, but the inspected final outputs show unequal scenario counts. The reason for this distribution has not been established from the inspected evidence. Do not describe the final dataset as 30 repetitions per scenario.

## CSV metrics export

`experiments/cdmas-h-ablation.csv` contains a comparison with these observed values:

| Metric | LLM-only | LLM+TRE |
|---|---:|---:|
| Success Rate | 43.33 | 83.33 |
| Repair Rate | 0.00 | 96.67 |
| First Pass Acceptance | 43.33 | 3.33 |
| Average Repairs | 0.00 | 3.76 |

The CSV export should be reconciled with the paper's metric definitions and the raw JSON records before submission. In particular, define precisely what constitutes a repair, a repair rate, a first-pass acceptance, and a retry. Do not infer a definition from the metric label alone.

## Interpretation of the no-TRE-repair baseline

The campaign label `LLM-only` is retained to match the original result files. Operationally, this condition disables the TRE intent-repair step; it does not disable all non-LLM processing. Intent validation, policy checks, blockchain-supported governance, and hierarchy application remain part of the reorganization workflow. The condition is therefore more precisely described as an LLM-based reorganization workflow without TRE repair.

Source inspection confirms that the repair operation is controlled by the TRE-enabled setting. A separate archived 30-record TRE-disabled dataset is consistent with this execution path. However, the exact runtime configuration and invocation used to generate the retained final LLM-only dataset were not preserved in the inspected evidence. Its precise execution provenance therefore remains unresolved.

## Interpretation of timing and execution metrics

The reported component latencies should not be assumed to sum to total latency. The inspected implementation records the duration of the final LLM generation attempt separately, whereas total latency covers a broader workflow that can include retries, prompt construction, validation, policy processing, governance, hierarchy application, and completion recording. Component timers may also remain zero when a stage is not reached or does not complete successfully.

Consequently, component latency averages and total latency describe different measurement scopes. In particular, blockchain latency averages that include records without transaction execution should not be interpreted as the average duration of successful blockchain transactions.

The CSV's repair rate represents a different measure from final task success and first-pass acceptance. These metrics should be defined separately in the manuscript and interpreted according to their actual recorded fields.

## Blockchain transaction coverage

The inspected final records contain transaction identifiers and nonzero blockchain latency in 13 of 30 LLM-only records and 25 of 30 LLM+TRE records. The remaining records have empty transaction identifiers and zero blockchain latency. These observations describe transaction-record coverage; they do not independently establish successful ledger commitment or validation for every transaction. Such claims require corresponding Fabric execution or ledger evidence.

## Configuration association and ambiguity

Inspected configuration contents:

- `experiments/campaign.yaml`: campaign name `cdmas-h-baseline`, 30 repetitions, scenarios S1–S4, `random_scenarios: false`.
- `experiments/campaign-llm-only.yaml`: campaign name `ablation-qwen2.5-3b-llm-only-final`, 30 repetitions, scenarios S1–S4, `random_scenarios: false`.
- `configs/experiment.yaml`: campaign `ablation-qwen2.5-3b-tre-final`, model `qwen2.5:3b`, TRE enabled, and `campaign_file: experiments/campaign.yaml`.
- `configs/experiment-controlled-qwen2.5-3b.yaml`: controlled campaign name and model.
- `configs/experiment-tre-backup.yaml`: a TRE configuration whose campaign name does not include `final`.

There is a configuration naming/association issue: `configs/experiment.yaml` points to `experiments/campaign.yaml`, whose internal campaign name is `cdmas-h-baseline`, not the TRE final campaign name. The exact runtime resolution and historical command-line invocation for the final TRE campaign were not established by this inspection. This must be resolved from run logs, source history, or execution records before claiming exact campaign reproducibility.

## Historical and intermediate artifacts

The repository also contains many files under `experiments/archive/`, `experiments/archive2/`, runtime folders, and explicitly named backups. The repository's `experiments/README.md` says these are historical, intermediate, or backup outputs.

Do not merge these files into the final ablation dataset or treat them as final evidence without a provenance-based justification.

## Provenance limitations

The inspected material establishes that the final JSON files are present, each has 30 records, their reported success counts, and matching paper-result copies. It does not by itself establish independent reproduction, full random-seed control, complete hardware/runtime conditions, or the exact invocation that generated each final file.
