# CDMAS-H Research Release Manifest

## Repository identity

- Project: CDMAS-H — An LLM-Assisted Framework for Dynamic Organization of Cross-Domain Hierarchical Multi-Agent Systems
- Repository: https://github.com/hosnyabbas/cdmas-h
- Repository visibility: Private (verified by the project owner)
- License: MIT
- Release tag: `v1.0.0`
- GitHub Release: published and confirmed by the project owner
- Release tag target commit: `118be7ad1e97054263435d6678499d0a328f554e`
- Tag object: `9027de86b45a2feb6c0a8be3c5b327ea77e358cf`
- Post-release documentation commit on `main`: `caddaaf5502272a71a01f2d27bed1989c2d764bc`
- Local working branch at verification: `integration/lifecycle-maintenance`
- Tracked files reported by inventory: 234

## Important distinction between release and current main

The annotated `v1.0.0` tag points to commit `118be7ad1e97054263435d6678499d0a328f554e`. The README clarification was committed later as `caddaaf5502272a71a01f2d27bed1989c2d764bc` and pushed to `main`.

Consequently, the revised README is present on the verified `main` branch but is not part of the immutable `v1.0.0` tag. Do not move or recreate the tag merely to include that documentation correction. If a later tagged release is warranted, create a new version after review.

## Release contents verified

The tagged tree contains:
- `README.md` (the README version at the time of tagging)
- `LICENSE`
- `CITATION.cff`
- `experiments/ablation-qwen2.5-3b-llm-only-final-results.json`
- `experiments/ablation-qwen2.5-3b-tre-final-results.json`
- matching paper-result copies under `paper-results/`
- `paper-results/campaign.yaml`
- `paper-results/experiment.yaml`
- `paper-results/planner_results.json`

The later `main` branch contains the revised README clarification.

## Final ablation artifact checksums

SHA-256 values observed in the working tree:

| Artifact | SHA-256 |
|---|---|
| `experiments/ablation-qwen2.5-3b-llm-only-final-results.json` | `b2d7dbff3d39234ab6a4ed45f2e324e3cceafa198bf0834cbf65eecac58e2e4e` |
| `experiments/ablation-qwen2.5-3b-tre-final-results.json` | `3a9a3eb92b80ff5cc573b951244a56d4ce65ff18c2e0ffa7b7836cfa6ab61097` |
| `paper-results/ablation-qwen2.5-3b-llm-only-final-results.json` | `b2d7dbff3d39234ab6a4ed45f2e324e3cceafa198bf0834cbf65eecac58e2e4e` |
| `paper-results/ablation-qwen2.5-3b-tre-final-results.json` | `3a9a3eb92b80ff5cc573b951244a56d4ce65ff18c2e0ffa7b7836cfa6ab61097` |

The `paper-results/` copies have identical hashes to their corresponding `experiments/` files. They are duplicate reporting copies, not independent observations.

## Verification scope and limitations

This manifest records command output and repository state supplied during the archival preparation. It is not a cryptographic signature, third-party audit, independent reproduction, or proof that every file in the repository is correct.

The release tag and its target commit are the immutable software-release reference. The later `main` commit is the documentation-updated repository state.
