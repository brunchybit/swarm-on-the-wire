# Protocol for a new experiment

Before writing experimental code, answer questions 1, 2 and 5 and plan how to present and verify the evidence in 3 and 4. Commit that plan. After collection, append observations and deviations without rewriting the prediction. If observations informed a prediction, identify it as exploratory.

## 1. What are we testing?

State the question, manipulated variable, comparison group, fixed settings, independent unit and scope. Name the controlled workload and the control condition separately. Explain what stays fixed, what the control still receives, and which part of the broader research question this workload cannot answer.

## 2. What do we predict?

Specify a direction, primary metric, meaningful effect threshold and what would count against the prediction. Predefine seeds, sample size, repeats, order, stopping rule, handling of errors and exclusions, paired analysis and uncertainty method. Separate secondary questions.

## 3. What did we observe?

Publish a readable table with denominators, units, paired differences, uncertainty and exceptions. Link each observation to the original output. Account for failures, missing rows and exclusions. Keep the interpretation separate from measured facts. Explain what the experiment leaves unresolved.

## 4. How can a reviewer check it?

Record the source revision, environment, configuration, commands and checksums. Provide one command to rebuild the display using archived rows and another to run the application afresh. State which results must match exactly and which may vary. Preserve reruns separately, including disagreements.

## 5. What would the result teach us that we do not already know, and why would it matter?

Identify the strongest existing evidence, including prior work and earlier experiments. State the remaining uncertainty and the engineering decision it affects. A replication can be valuable when it tests whether a finding holds in a new setting.

Before implementation, explain what you would do if the prediction holds, fails or remains unresolved. Name a competing explanation and the observation that could distinguish it. Check whether the workload gives the proposed mechanism a chance to affect the primary outcome. If every plausible outcome would leave the same uncertainty, revise the design first.

After collection, revisit the question. Distinguish what changed in our understanding from what remains speculative. See the [design note for 004](../docs/research-plan.md#when-can-an-update-change-a-decision).

### Literature review and interpretation

Include the following in each study README under question 5. Commit the first four items with the protocol before implementation. Append the fifth with the evidence. Keep the original review intact and date later additions so readers can see what informed the design.

1. **Prior work.** Identify the closest published work and relevant earlier experiments. Include credible contrary evidence. Briefly record where you looked, the search terms and the date. If you found no close comparison, describe the search limits and leave novelty open.
2. **Established findings.** For each source, state what it measured or derived, under which conditions and what it can support here. Link the exact claim to the primary source, including a section, figure or table when useful. Distinguish the authors’ findings from our interpretation.
3. **Research gap.** Name the unresolved question and why existing evidence cannot settle it. Identify a design choice the review informed, such as the baseline, control or outcome.
4. **Contribution.** Say whether the study replicates, extends or challenges prior work. Name what stays comparable and what changes. Label our own thresholds and modeling assumptions explicitly.
5. **Interpretation after collection.** Compare the observed direction, magnitude and uncertainty with prior findings wherever the measures are comparable. Explain agreements, disagreements and limits, including null results. Link to our raw evidence and state which decision changed or remains open. Mark sources discovered after collection as retrospective.

Prefer peer-reviewed research for empirical claims. Give authors, year, title, venue and a stable link or DOI. Check publication status against the venue. Identify journal and conference papers, workshop papers, preprints and technical standards separately. State when peer review is unverified. Use standards for specified behavior and measurements for performance claims.

In the pull request, link the review and identify the design choice it informed. At evidence review, check the interpretation against both the cited sources and the recorded observations.

## Branch and commit workflow

1. From an up-to-date local main, create `git switch -c experiment/<id>-<slug> main`. Use a new numbered directory for each study. See the [study index](README.md) for existing examples. Add the new study’s runner settings and report checks before collecting data.
2. Commit the five-question protocol and analysis plan before implementation. Use `protocol(<id>): <question>`. Label any already-seen data exploratory. Record changes to the plan and why they were needed.
3. Commit the tested runner, settings, analysis and automation as `experiment(<id>): <change>`. Check `git status --short` is empty. Run `make -C experiments collect STUDY=<id>-<slug>`. The script exports HEAD, records its full ID and generates data under the ignored runs directory. Preserve any failed attempts and explain deviations.
4. Inspect every condition, check counts and hashes, and regenerate the report. Copy only revision, manifest.json, SHA256SUMS, raw/, evidence.md and a short README into a new study results directory. The first clean replication uses published/. Keep later replications in separate directories and add them to verification. Exclude the exported source tree and tarball.
5. Commit the evidence and interpretation as `evidence(<id>): <finding>`. Check that `git merge-base --is-ancestor <source-sha> HEAD` succeeds. Verify from a separate checkout. Include the protocol, source and evidence commits in the review description.

Keep the source commit reachable from main using a merge commit or fast-forward. Avoid squash merges, rebasing published commits and force pushes that remove recorded revisions. For corrections, append a new run and identify which earlier claim changed. Checksums detect changed bytes against the recorded manifest. They cannot establish when a hypothesis was formed.
