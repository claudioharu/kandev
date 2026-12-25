---
id: "01-profile-launch"
specification_version: 1
title: "Resolve and launch the selected profile"
status: in_progress
wave: 1
depends_on: []
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-001
  - REQ-OFFICE-REMOTE-DOCKER-002
acceptance_criteria:
  - AC-OFFICE-REMOTE-DOCKER-001.7
  - AC-OFFICE-REMOTE-DOCKER-001.8
  - AC-OFFICE-REMOTE-DOCKER-002.1
  - AC-OFFICE-REMOTE-DOCKER-002.2
  - AC-OFFICE-REMOTE-DOCKER-002.3
  - AC-OFFICE-REMOTE-DOCKER-002.6
  - AC-OFFICE-REMOTE-DOCKER-002.7
system_design:
  - ../../specs/office/system-design/remote-docker-executor-selection.md
---

# Task 01: Resolve and launch the selected profile

## Summary

Store an executor profile ID with the Office preference and use it for every run. Reject ineligible profiles on save and at launch.

## In scope

- Add the profile ID to the preference and onboarding contracts.
- Validate human writes and block agent-supplied profile IDs.
- Launch runs with and without a task through the shared profile resolution.
- Preserve current behavior for local preferences.

## Out of scope

- Container file delivery and API address, owned by Task 02.
- Rendered UI, owned by Task 03.

## Acceptance

- Both launch paths receive the complete configuration of the selected profile.
- An ineligible profile never causes a local launch.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/backendapp/main.go",
    "apps/backend/internal/backendapp/office_executor_profiles.go",
    "apps/backend/internal/backendapp/office_executor_profiles_test.go",
    "apps/backend/internal/backendapp/office_run_session_launcher.go",
    "apps/backend/internal/office/agents/executor_preference_test.go",
    "apps/backend/internal/office/agents/handler.go",
    "apps/backend/internal/office/agents/service.go",
    "apps/backend/internal/office/agents/service_test.go",
    "apps/backend/internal/office/onboarding/dto.go",
    "apps/backend/internal/office/onboarding/executor_profile_test.go",
    "apps/backend/internal/office/onboarding/handler.go",
    "apps/backend/internal/office/onboarding/service.go",
    "apps/backend/internal/office/onboarding/service_test.go",
    "apps/backend/internal/office/projects/executor_config_test.go",
    "apps/backend/internal/office/projects/handler.go",
    "apps/backend/internal/office/projects/service.go",
    "apps/backend/internal/office/runtime/actions.go",
    "apps/backend/internal/office/runtime/executor_profile_test.go",
    "apps/backend/internal/office/runtime/handler.go",
    "apps/backend/internal/office/service/executor_profile_launch_test.go",
    "apps/backend/internal/office/service/executor_resolver.go",
    "apps/backend/internal/office/service/executor_resolver_test.go",
    "apps/backend/internal/office/service/scheduler_integration.go",
    "apps/backend/internal/office/service/service.go",
    "apps/backend/internal/office/shared/executor_preference.go",
    "apps/backend/internal/office/shared/executor_preference_test.go",
    "apps/backend/internal/orchestrator/executor/executor_execute.go",
    "apps/backend/internal/orchestrator/executor/executor_state.go",
    "apps/backend/internal/orchestrator/executor/profile_launch.go",
    "apps/backend/internal/orchestrator/executor/profile_launch_test.go",
    "apps/backend/internal/orchestrator/executor_profile_launch.go"
  ],
  "scenarios": [
    {
      "id": "write-validation",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.7"
      ],
      "setup": "missing, owned, and wrong-type profiles",
      "action": "save each through onboarding, agent, and project writes",
      "expected": "each write is rejected and stored data is unchanged",
      "check": "go test ./internal/office/... ./internal/backendapp ./internal/orchestrator/executor",
      "surfaces": [],
      "owner": "01-profile-launch"
    },
    {
      "id": "agent-cannot-select",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.8"
      ],
      "setup": "an Office agent with creation permission",
      "action": "supply a profile ID, then omit it",
      "expected": "the first request is rejected and the second inherits the preference",
      "check": "go test ./internal/office/... ./internal/backendapp ./internal/orchestrator/executor",
      "surfaces": [],
      "owner": "01-profile-launch"
    },
    {
      "id": "launch-resolution",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-002.1",
        "AC-OFFICE-REMOTE-DOCKER-002.2",
        "AC-OFFICE-REMOTE-DOCKER-002.3"
      ],
      "setup": "agent and project with different profiles",
      "action": "launch with and without a task",
      "expected": "both launches use the agent profile and its parent executor",
      "check": "go test ./internal/office/... ./internal/backendapp ./internal/orchestrator/executor",
      "surfaces": [],
      "owner": "01-profile-launch"
    },
    {
      "id": "launch-failure",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-002.6",
        "AC-OFFICE-REMOTE-DOCKER-002.7"
      ],
      "setup": "deleted profile and an existing local preference",
      "action": "launch each",
      "expected": "the first fails with its cause and the second launches locally",
      "check": "go test ./internal/office/... ./internal/backendapp ./internal/orchestrator/executor",
      "surfaces": [],
      "owner": "01-profile-launch"
    }
  ]
}
```

## Verification

Run these commands from the repository root. Each scenario names its effect.

```bash
cd apps/backend && go test ./internal/office/... ./internal/backendapp ./internal/orchestrator/executor
```

## Files likely touched

- `apps/backend/internal/backendapp/main.go`
- `apps/backend/internal/backendapp/office_executor_profiles.go`
- `apps/backend/internal/backendapp/office_executor_profiles_test.go`
- `apps/backend/internal/backendapp/office_run_session_launcher.go`
- `apps/backend/internal/office/agents/executor_preference_test.go`
- `apps/backend/internal/office/agents/handler.go`
- `apps/backend/internal/office/agents/service.go`
- `apps/backend/internal/office/onboarding/dto.go`
- `apps/backend/internal/office/onboarding/executor_profile_test.go`
- `apps/backend/internal/office/onboarding/handler.go`
- `apps/backend/internal/office/onboarding/service.go`
- `apps/backend/internal/office/onboarding/service_test.go`
- `apps/backend/internal/office/projects/executor_config_test.go`
- `apps/backend/internal/office/projects/handler.go`
- `apps/backend/internal/office/projects/service.go`
- `apps/backend/internal/office/runtime/actions.go`
- `apps/backend/internal/office/runtime/executor_profile_test.go`
- `apps/backend/internal/office/runtime/handler.go`
- `apps/backend/internal/office/service/executor_profile_launch_test.go`
- `apps/backend/internal/office/service/executor_resolver.go`
- `apps/backend/internal/office/service/scheduler_integration.go`
- `apps/backend/internal/office/service/service.go`
- `apps/backend/internal/office/shared/executor_preference.go`
- `apps/backend/internal/office/shared/executor_preference_test.go`
- `apps/backend/internal/orchestrator/executor/executor_execute.go`
- `apps/backend/internal/orchestrator/executor/profile_launch.go`
- `apps/backend/internal/orchestrator/executor/profile_launch_test.go`
- `apps/backend/internal/orchestrator/executor_profile_launch.go`

## Dependencies

None.

## Risks

- Reusing only the executor type for a run without a task would lose trust or policy data.

## Results

Implemented. The new tests failed first and now pass.

- The commands were run package by package and split into parallel shards.
- This machine has Git 2.25, which lacks options that many existing tests use.
  Every failing test also fails on a clean copy of the base commit `1b4e00dfac`.
  No test fails only with this change.
- `internal/orchestrator` was also compared with the base: the same 16 names
  fail on both.

### Resume

Blocker: the exact command cannot exit with zero on this machine because of the
base failures above. Run it with Git 2.28 or later, record the evidence, and mark
this order done.
