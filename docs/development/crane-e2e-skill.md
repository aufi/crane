# Using the Crane E2E skill

Use the [Crane E2E skill](../../.claude/skills/crane-e2e-tests/SKILL.md) when
asking an agent to add, change, review, or debug an end-to-end test. Its source
is `.claude/skills/crane-e2e-tests/SKILL.md`.

## How do I ask for E2E work?

In Claude Code, start a session from the repository root and invoke
`/crane-e2e-tests` with your request. Start a new session if you just pulled a
revision that adds or changes the skill.

For [Fullsend](fullsend.md), put the same request in a GitHub issue, then post
`/fs-code` as a separate comment. `/crane-e2e-tests` selects instructions in a
local Claude Code session. `/fs-code` starts Fullsend's issue implementation
and PR publication workflow.

## What should the request say?

Name the behavior to test, the existing spec or intended tier, the source and
target platforms, and what must be true on the target. State whether live
clusters are available and include any required credentials mode, transfer
mode, or plugin revision.

For example:

```text
Extend the tier0 MTA-810 ConfigMap migration spec to cover a ConfigMap with
multiple data keys, including one multiline value. Use namespace-admin
credentials on both a Kubernetes (minikube) source and a Kubernetes (minikube)
target. The scenario passes when the target ConfigMap contains exactly the
source keys and values after export, transform, and apply. No PVC transfer is
involved. If test clusters are unavailable, identify the spec and platform
pair for PR CI and report that live verification has not run.
```

## How do I verify the result?

- Use the [testing guide](testing.md) for the cluster-free checks and the
  [focused Ginkgo command](testing.md#run-a-focused-ginkgo-spec).
- In the local output or the current PR's Ginkgo report, find the exact spec
  and confirm that it passed. A green job with a skipped spec or zero specs
  selected does not verify the scenario. Neither does suite compilation.
- Check the run configuration and logs for the actual source and target
  platforms and, for PVC scenarios, the effective direct or indirect transfer
  mode. Report any required platform pair or mode that did not run.

If Fullsend had no clusters before publication, look in the PR test plan for
the local check results and the exact scenario still to verify. For suite flags
and dependencies, see the [E2E README](../../e2e-tests/README.md).
