# Working on Swarm on the Wire

This repository contains a Go experiment on communication between cooperating workers. The research question is open. A reliable queue that replaces stale updates may explain a benefit initially attributed to UDP.

## Where changes belong

- Keep [README.md](README.md) focused on what a visitor can run today and how to interpret the output.
- Keep hypotheses, experimental design, limitations, and future work in [the research plan](docs/research-plan.md). Label proposed experiments separately from implemented behavior.
- Keep instructions for coding agents here. The personal site lives in a separate repository at `~/Projects/brunchybit_dot_com`. The planned playground and blog announcement are separate deliverables.

## Development workflow

1. Verify assumptions against the code. Start with `main.go` for flags, run order, and JSON output, `search.go` for workload generation, scheduling, and metrics, and `wire.go` for network behavior.
2. Use test-driven development for behavior changes. Add a focused failing test, confirm the failure, implement the change, then refactor. Existing coverage lives in `search_test.go`.
3. Format changed Go files with `gofmt -w`. Run `go vet ./...` and `go test -race ./...` after Go changes. For runner changes, test the working tree directly with `go run .` and check row count, policy coverage and answers. The README rerun reconstructs the archived runner, so it cannot validate new runner code.
4. Update the relevant documentation alongside changes to flags, metrics, or experimental conditions. Report what you ran and any checks you could not complete.

If Python tooling is introduced, add packages with `uv add` instead of editing dependencies in `pyproject.toml` directly. For FastAPI work with uv, audit client choices and call sites for blocking I/O and missing awaits.

## Experiment integrity

- Follow the [literature review and interpretation requirements](experiments/CONTRIBUTING.md#literature-review-and-interpretation). Read primary sources, verify publication status and record how prior findings shape the protocol. After collection compare results with that evidence and label retrospective additions.
- Before writing experimental code, answer the fifth protocol question. Check prior evidence, identify the decision the study could change, and show how the outcome can distinguish competing explanations. Revise a design that cannot answer its question.

- Check results against the exhaustive oracle. Exercise inputs with and without zero, valid lower bounds, obsolete or duplicate updates, and total observation loss.
- Keep final results reliable when testing lossy observations. Workers may use their local best and received updates for pruning. Reserve the coordinator’s global snapshot for measurement.
- Compare policies on matched inputs. Keep the send schedule, workload, and encoding fixed when isolating a queue change. Document intentional differences and update tests for any change to counter definitions.
- Distinguish simulated drops from network loss and unread messages. Scheduling affects delivery even with a fixed seed. Avoid timing assertions that depend on one policy winning.
- Support performance claims with recorded commands, revisions, settings, raw observations, and repeated trials. State which measurements came from loopback, separate processes, or separate hosts. Include negative results.

## Recording experiments

- Use the [study protocol](experiments/CONTRIBUTING.md) and [experiment log](experiments/README.md) for each new study. Record the question, prediction and analysis plan before collecting data. Preserve the original revision and label retrospective analyses.
- Keep the runner and analysis in Go. Generate readable evidence from immutable raw outputs and test that the archived reports regenerate exactly. Preserve failures, ties and contrary observations.
- Link claims to the relevant comparison and source rows. Verify the archived calculation separately from a fresh run. Record reruns separately and explain observed discrepancies. A repeat on the same host and seeds is a local replication.

## Git history for research

- Follow the [branch and commit workflow](experiments/CONTRIBUTING.md#branch-and-commit-workflow). Use one experiment branch per study and separate protocol, implementation and evidence commits. Preserve the recorded commits when merging.
- Collect new evidence from a clean committed revision with the runner and analysis pinned together. Record the full source SHA automatically. Keep exploratory runs distinct from confirmatory tests and preserve original observations, discrepancies and failures.
- Check the source is reachable and compare the regenerated report with the archive before claiming reproduction. Keep 001’s historical patch solely for its retrospective pilot.
