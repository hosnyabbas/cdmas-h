# Experiment artifacts

The `*-final-results.json` files at the top level are the retained final
ablation outputs. Historical, intermediate, and backup outputs are stored
in `archive/`, `archive2/`, and explicitly named backup files.

`cdmas-h-ablation.csv` contains the ablation metrics export.
Campaign configurations are retained alongside the experiment outputs.

The `paper-results/` directory retains copies used for paper reporting.
These copies are not additional independent runs.

Before reproducing or comparing results, verify the configuration,
model, software version, run identifiers, and provenance of each artifact.
Do not combine archived or backup outputs with final results unless the
experimental protocol explicitly requires it.
