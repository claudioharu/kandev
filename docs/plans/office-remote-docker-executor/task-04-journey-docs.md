---
id: "04-journey-docs"
specification_version: 1
title: "Verify the journey and document it"
status: in_progress
wave: 3
depends_on:
  - "01-profile-launch"
  - "02-container-context"
  - "03-selection-ui"
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-001
  - REQ-OFFICE-REMOTE-DOCKER-002
acceptance_criteria:
  - AC-OFFICE-REMOTE-DOCKER-001.1
  - AC-OFFICE-REMOTE-DOCKER-002.1
  - AC-OFFICE-REMOTE-DOCKER-002.2
  - AC-OFFICE-REMOTE-DOCKER-002.4
  - AC-OFFICE-REMOTE-DOCKER-002.5
system_design:
  - ../../specs/office/system-design/remote-docker-executor-selection.md
---

# Task 04: Verify the journey and document it

## Summary

Prove the complete Office journey on a remote Docker daemon and document its prerequisites.

## In scope

- Add one integrated remote Docker Office test.
- Document profile selection.

## Out of scope

- Changes to production validation for test convenience.

## Acceptance

- A coordinator created in the wizard completes work in the selected remote container.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/cmd/mock-agent/SCENARIOS.md",
    "apps/backend/cmd/mock-agent/office_runtime_scenario.go",
    "apps/backend/cmd/mock-agent/office_runtime_scenario_test.go",
    "apps/backend/cmd/mock-agent/scenarios.go",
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
    "apps/backend/internal/backendapp/office_executor_profiles.go",
    "apps/backend/internal/backendapp/office_executor_profiles_test.go",
    "apps/backend/internal/backendapp/office_run_session_launcher.go",
    "apps/backend/internal/common/officerelay/officerelay.go",
    "apps/backend/internal/common/officerelay/officerelay_test.go",
    "apps/backend/internal/mcp/server/backend_client.go",
    "apps/backend/internal/mcp/server/backend_client_test.go",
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
    "apps/backend/internal/office/service/env_builder.go",
    "apps/backend/internal/office/service/executor_profile_launch_test.go",
    "apps/backend/internal/office/service/executor_resolver.go",
    "apps/backend/internal/office/service/executor_resolver_test.go",
    "apps/backend/internal/office/service/kubernetes_parity_test.go",
    "apps/backend/internal/office/service/scheduler_integration.go",
    "apps/backend/internal/office/service/service.go",
    "apps/backend/internal/office/service/skill_lookup.go",
    "apps/backend/internal/office/shared/executor_preference.go",
    "apps/backend/internal/office/shared/executor_preference_test.go",
    "apps/backend/internal/orchestrator/executor/executor_execute.go",
    "apps/backend/internal/orchestrator/executor/executor_state.go",
    "apps/backend/internal/orchestrator/executor/profile_launch.go",
    "apps/backend/internal/orchestrator/executor/profile_launch_test.go",
    "apps/backend/internal/orchestrator/executor_profile_launch.go",
    "apps/web/app/office/agents/[id]/components/agent-configuration-tab.test.tsx",
    "apps/web/app/office/agents/[id]/components/agent-configuration-tab.tsx",
    "apps/web/app/office/agents/components/create-agent-dialog.test.ts",
    "apps/web/app/office/agents/components/create-agent-dialog.tsx",
    "apps/web/app/office/projects/[id]/project-executor-section.tsx",
    "apps/web/app/office/projects/create-project-dialog.tsx",
    "apps/web/app/office/setup/setup-wizard.test.ts",
    "apps/web/app/office/setup/setup-wizard.tsx",
    "apps/web/app/office/setup/step-agent.tsx",
    "apps/web/app/office/setup/step-review.tsx",
    "apps/web/components/combobox.test.tsx",
    "apps/web/components/combobox.tsx",
    "apps/web/components/office/office-executor-field.tsx",
    "apps/web/components/office/office-executor-options.test.ts",
    "apps/web/components/office/office-executor-options.ts",
    "apps/web/components/office/use-office-executor-types.ts",
    "apps/web/e2e/fixtures/remote-docker-test-base.ts",
    "apps/web/e2e/helpers/office-api-client.ts",
    "apps/web/e2e/helpers/office-remote-docker.ts",
    "apps/web/e2e/tests/office/mobile-onboarding.spec.ts",
    "apps/web/e2e/tests/office/onboarding.spec.ts",
    "apps/web/e2e/tests/remote-docker/office-remote-docker.spec.ts",
    "apps/web/hooks/domains/settings/use-executor-catalogue.ts",
    "apps/web/lib/api/domains/office-api.ts",
    "apps/web/lib/api/domains/office-extended-api.ts",
    "apps/web/lib/api/domains/office-project-normalize.test.ts",
    "apps/web/lib/api/domains/office-project-normalize.ts",
    "apps/web/lib/types/agent-profile.ts",
    "apps/web/src/locales/en/office.json",
    "apps/web/src/locales/fr/office.json",
    "apps/web/src/locales/ja/office.json",
    "apps/web/src/locales/ko/office.json",
    "apps/web/src/locales/pseudo/office.json",
    "apps/web/src/locales/pt-pt/office.json",
    "apps/web/src/locales/zh-cn/office.json",
    "apps/web/src/locales/zh-hk/office.json",
    "apps/web/src/locales/zh-tw/office.json",
    "docs/public/executors.md",
    "docs/public/office-getting-started.md"
  ],
  "scenarios": [
    {
      "id": "office-remote-docker-journey",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.1",
        "AC-OFFICE-REMOTE-DOCKER-002.1",
        "AC-OFFICE-REMOTE-DOCKER-002.2",
        "AC-OFFICE-REMOTE-DOCKER-002.4",
        "AC-OFFICE-REMOTE-DOCKER-002.5"
      ],
      "setup": "the SSH Docker fixture",
      "action": "complete setup, run the first task, then a run without a task",
      "expected": "both runs use the remote container, read a skill, and update Kandev through the CLI",
      "check": "pnpm --filter @kandev/web e2e:run -- --project=containers tests/remote-docker/office-remote-docker.spec.ts",
      "surfaces": [
        "desktop"
      ],
      "risk": "standard",
      "cadence": "integrated",
      "owner": "04-journey-docs"
    }
  ]
}
```

## Verification

Run these commands from the repository root. Each scenario names its effect.

```bash
cd apps
pnpm --filter @kandev/web e2e:run -- --project=containers tests/remote-docker/office-remote-docker.spec.ts
```

## Files likely touched

- `apps/backend/cmd/mock-agent/SCENARIOS.md`
- `apps/backend/cmd/mock-agent/office_runtime_scenario.go`
- `apps/backend/cmd/mock-agent/office_runtime_scenario_test.go`
- `apps/backend/cmd/mock-agent/scenarios.go`
- `apps/web/e2e/helpers/office-api-client.ts`
- `apps/web/e2e/helpers/office-remote-docker.ts`
- `apps/web/e2e/tests/remote-docker/office-remote-docker.spec.ts`
- `docs/public/executors.md`
- `docs/public/office-getting-started.md`

## Dependencies

Tasks 01, 02, and 03.

## Risks

- The mock agent must run the command line inside the container to prove the relay.

## Results

Documentation and the integrated test are written. The integrated test has not
run, because this machine has no Docker daemon. Playwright lists it and it passes
the type check.

- The mock agent has a new `office-runtime` scenario. It reads a delivered skill
  and runs `$KANDEV_CLI` with its own environment.
- The same scenario passed in a temporary browser-suite test with the local
  executor, for a task and for a routine without a task. This does not prove the
  container path.

### Resume

Blocker: Docker is required. On a Docker host, rebuild the backend and web
bundles, run the command in Verification, and record the result.
