---
id: "02-container-context"
specification_version: 1
title: "Deliver Office context to the container"
status: in_progress
wave: 1
depends_on: []
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-002
acceptance_criteria:
  - AC-OFFICE-REMOTE-DOCKER-002.4
  - AC-OFFICE-REMOTE-DOCKER-002.5
  - AC-OFFICE-REMOTE-DOCKER-002.8
system_design:
  - ../../specs/office/system-design/remote-docker-executor-selection.md
---

# Task 02: Deliver Office context to the container

## Summary

Deliver skills and instructions through the Docker Engine API. Relay Office command line requests through the existing agent stream.

## In scope

- Switch remote Docker from local delivery to manifest delivery.
- Write files after workspace preparation and before agent start, including on reuse.
- Relay Office API requests over the agent stream and validate them in the backend.

## Out of scope

- Profile resolution, owned by Task 01.

## Acceptance

- The container holds the current manifest at the path given in the prompt.
- The command line reaches Kandev without a network route from the container, and the relay rejects foreign credentials and other API paths.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/agent/runtime/agentctl/control.go",
    "apps/backend/internal/agent/runtime/lifecycle/container.go",
    "apps/backend/internal/agent/runtime/lifecycle/docker_launch.go",
    "apps/backend/internal/agent/runtime/lifecycle/docker_prepare_no_repository_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/executor_docker.go",
    "apps/backend/internal/agent/runtime/lifecycle/executor_remote_docker.go",
    "apps/backend/internal/agent/runtime/lifecycle/manager.go",
    "apps/backend/internal/agent/runtime/lifecycle/mcp_identity.go",
    "apps/backend/internal/agent/runtime/lifecycle/office_relay_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/remote_docker_inputs.go",
    "apps/backend/internal/agent/runtime/lifecycle/remote_docker_inputs_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/remote_docker_skills.go",
    "apps/backend/internal/agent/runtime/lifecycle/remote_docker_skills_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/skill/delivery.go",
    "apps/backend/internal/agent/runtime/lifecycle/skill/deployer_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/skill/paths.go",
    "apps/backend/internal/agent/runtime/lifecycle/streams.go",
    "apps/backend/internal/agentctl/server/api/auth.go",
    "apps/backend/internal/agentctl/server/api/office_relay.go",
    "apps/backend/internal/agentctl/server/api/office_relay_test.go",
    "apps/backend/internal/agentctl/server/api/server.go",
    "apps/backend/internal/agentctl/server/config/config.go",
    "apps/backend/internal/agentctl/server/instance/instance.go",
    "apps/backend/internal/agentctl/server/instance/manager.go",
    "apps/backend/internal/agentctl/server/process/manager.go",
    "apps/backend/internal/agentctl/server/process/office_relay_test.go",
    "apps/backend/internal/backendapp/helpers.go",
    "apps/backend/internal/backendapp/main.go",
    "apps/backend/internal/backendapp/office_api_relay.go",
    "apps/backend/internal/backendapp/office_api_relay_test.go",
    "apps/backend/internal/common/officerelay/officerelay.go",
    "apps/backend/internal/common/officerelay/officerelay_test.go",
    "apps/backend/internal/mcp/server/backend_client.go",
    "apps/backend/internal/mcp/server/backend_client_test.go",
    "apps/backend/internal/office/service/env_builder.go",
    "apps/backend/internal/office/service/kubernetes_parity_test.go",
    "apps/backend/internal/office/service/scheduler_integration.go",
    "apps/backend/internal/office/service/skill_lookup.go"
  ],
  "scenarios": [
    {
      "id": "manifest-delivery",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-002.4"
      ],
      "setup": "a manifest with a skill, support file, and instructions",
      "action": "prepare a new container and reuse it with a changed manifest",
      "expected": "files follow the clone, match the prompt path, and stale managed skills are absent",
      "check": "go test -trimpath ./internal/common/officerelay ./internal/agentctl/server/api ./internal/agentctl/server/instance ./internal/agent/runtime/lifecycle/... ./internal/office/... ./internal/backendapp",
      "surfaces": [],
      "risk": "high",
      "cadence": "early",
      "owner": "02-container-context"
    },
    {
      "id": "api-access",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-002.5"
      ],
      "setup": "an instance with the relay enabled",
      "action": "send a command line request through the instance port",
      "expected": "the stream carries it, the response returns unchanged, and the agent environment names the relay",
      "check": "go test -trimpath ./internal/common/officerelay ./internal/agentctl/server/api ./internal/agentctl/server/instance ./internal/agent/runtime/lifecycle/... ./internal/office/... ./internal/backendapp",
      "surfaces": [],
      "owner": "02-container-context",
      "risk": "high",
      "cadence": "early"
    },
    {
      "id": "relay-boundary",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-002.8"
      ],
      "setup": "missing, foreign, and valid tokens",
      "action": "relay allowed and disallowed paths",
      "expected": "only the matching agent and allowed paths reach the API",
      "check": "go test -trimpath ./internal/common/officerelay ./internal/agentctl/server/api ./internal/agentctl/server/instance ./internal/agent/runtime/lifecycle/... ./internal/office/... ./internal/backendapp",
      "surfaces": [],
      "owner": "02-container-context",
      "risk": "high",
      "cadence": "early"
    }
  ]
}
```

## Verification

Run these commands from the repository root. Each scenario names its effect.

```bash
cd apps/backend && go test -trimpath ./internal/common/officerelay ./internal/agentctl/server/api ./internal/agentctl/server/instance ./internal/agent/runtime/lifecycle/... ./internal/office/... ./internal/backendapp
```

## Files likely touched

- `apps/backend/internal/agent/runtime/agentctl/control.go`
- `apps/backend/internal/agent/runtime/lifecycle/container.go`
- `apps/backend/internal/agent/runtime/lifecycle/docker_launch.go`
- `apps/backend/internal/agent/runtime/lifecycle/docker_prepare_no_repository_test.go`
- `apps/backend/internal/agent/runtime/lifecycle/executor_docker.go`
- `apps/backend/internal/agent/runtime/lifecycle/executor_remote_docker.go`
- `apps/backend/internal/agent/runtime/lifecycle/manager.go`
- `apps/backend/internal/agent/runtime/lifecycle/mcp_identity.go`
- `apps/backend/internal/agent/runtime/lifecycle/office_relay_test.go`
- `apps/backend/internal/agent/runtime/lifecycle/remote_docker_skills.go`
- `apps/backend/internal/agent/runtime/lifecycle/remote_docker_skills_test.go`
- `apps/backend/internal/agent/runtime/lifecycle/skill/delivery.go`
- `apps/backend/internal/agent/runtime/lifecycle/skill/deployer_test.go`
- `apps/backend/internal/agent/runtime/lifecycle/skill/paths.go`
- `apps/backend/internal/agent/runtime/lifecycle/streams.go`
- `apps/backend/internal/agentctl/server/api/auth.go`
- `apps/backend/internal/agentctl/server/api/office_relay.go`
- `apps/backend/internal/agentctl/server/api/office_relay_test.go`
- `apps/backend/internal/agentctl/server/api/server.go`
- `apps/backend/internal/agentctl/server/config/config.go`
- `apps/backend/internal/agentctl/server/instance/instance.go`
- `apps/backend/internal/agentctl/server/instance/manager.go`
- `apps/backend/internal/agentctl/server/process/manager.go`
- `apps/backend/internal/agentctl/server/process/office_relay_test.go`
- `apps/backend/internal/backendapp/helpers.go`
- `apps/backend/internal/backendapp/office_api_relay.go`
- `apps/backend/internal/backendapp/office_api_relay_test.go`
- `apps/backend/internal/common/officerelay/officerelay.go`
- `apps/backend/internal/common/officerelay/officerelay_test.go`
- `apps/backend/internal/mcp/server/backend_client.go`
- `apps/backend/internal/mcp/server/backend_client_test.go`
- `apps/backend/internal/office/service/env_builder.go`
- `apps/backend/internal/office/service/kubernetes_parity_test.go`
- `apps/backend/internal/office/service/skill_lookup.go`

## Dependencies

None.

## Risks

- Writing into the workspace before the clone would break preparation.
- Local Docker delivery must not change.

## Results

Implemented. The new tests failed first and now pass.

- The commands were run package by package and split into parallel shards.
- This machine has Git 2.25, which lacks options that many existing tests use.
  Every failing test also fails on a clean copy of the base commit `1b4e00dfac`.
  No test fails only with this change.
- A launch without a repository ran `git clone` without a URL and stopped the
  container. `docker_prepare_no_repository_test.go` reproduces this. The prepare
  script now creates the workspace. Local Docker shares the correction.
- New Docker containers did not receive the MCP mode. This is corrected for Local
  Docker too.

### Resume

Blocker: the exact command cannot exit with zero on this machine because of the
base failures above. Run it with Git 2.28 or later, record the evidence, and mark
this order done.
