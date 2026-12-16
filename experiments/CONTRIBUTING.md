# Protocol for a new experiment

Record the first two sections and the analysis plan before collecting observations. Preserve the dated revision. Add deviations and findings afterwards. If observations informed a prediction, identify it as exploratory.

## 1. What are we testing?

State the question, manipulated variable, comparison group, fixed settings, independent unit and scope. Name the controlled workload and the control condition separately. Explain what stays fixed, what the control still receives, and which part of the broader research question this workload cannot answer.

## 2. What do we predict?

Specify a direction, primary metric, meaningful effect threshold and what would count against the prediction. Predefine seeds, sample size, repeats, order, stopping rule, handling of errors and exclusions, paired analysis and uncertainty method. Separate secondary questions.

## 3. What did we observe?

Publish a readable table with denominators, units, paired differences, uncertainty and exceptions. Link each observation to the original output. Account for failures, missing rows and exclusions. Keep the interpretation separate from measured facts. Explain what the experiment leaves unresolved.

## 4. How can a reviewer check it?

Record the source revision, environment, configuration, commands and checksums. Provide one command to rebuild the display using archived rows and another to run the application afresh. State which results must match exactly and which may vary. Preserve reruns separately, including disagreements.

## Branch and commit workflow

1. From an up-to-date local main, create `git switch -c experiment/<id>-<slug> main`. Use a new numbered directory for each study. The current scripts implement 001, 002 and 003. Adapt its runner settings and report checks before collecting a different study.
2. Commit the protocol and analysis plan first. Use `protocol(<id>): <question>`. Label any already-seen data exploratory. Record changes to the plan and why they were needed.
3. Commit the tested runner, settings, analysis and automation as `experiment(<id>): <change>`. Check `git status --short` is empty. Run `make -C experiments collect STUDY=<id>-<slug>`. The script exports HEAD, records its full ID and generates data under the ignored runs directory. Preserve any failed attempts and explain deviations.
4. Inspect every condition, check counts and hashes, and regenerate the report. Copy only revision, manifest.json, SHA256SUMS, raw/, evidence.md and a short README into a new study results directory. The first clean replication uses published/. Keep later replications in separate directories and add them to verification. Exclude the exported source tree and tarball.
5. Commit the evidence and interpretation as `evidence(<id>): <finding>`. Check that `git merge-base --is-ancestor <source-sha> HEAD` succeeds. Verify from a separate checkout. Include the protocol, source and evidence commits in the review description.

Keep the source commit reachable from main using a merge commit or fast-forward. Avoid squash merges, rebasing published commits and force pushes that remove recorded revisions. For corrections, append a new run and identify which earlier claim changed. Checksums detect changed bytes against the recorded manifest. They cannot establish when a hypothesis was formed.
