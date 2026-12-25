---
status: draft
system: office
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-001
  - REQ-OFFICE-REMOTE-DOCKER-002
---

# Office Remote Docker Executor Selection System Design

## Purpose and boundaries

This design carries a concrete executor profile from the Office forms to the
runtime. It reuses the SSH target, host-key trust, image, and container
lifecycle of the
[remote Docker executor](../../executors/system-design/remote-docker-executor.md)
and its [container inputs](../../executors/system-design/remote-docker-container-inputs.md).

Today `SchedulerIntegration` assigns `ExecutorConfig.Type` to
`LaunchContext.ExecutorID`. The orchestrator accepts standalone type aliases such
as `local_pc` in that field, but looks up any other value as an executor row.
`remote_docker` is not a row ID, so the launch fails with
`executor "remote_docker" was not found`. Several remote Docker executors can
exist, so the type alone can never identify the host.

## Requirement mapping

| Requirement | Design section |
| --- | --- |
| `AC-OFFICE-REMOTE-DOCKER-001.1` to `.6` | [Frontend](#frontend) |
| `AC-OFFICE-REMOTE-DOCKER-001.7`, `.8` | [Validation and security](#validation-and-security) |
| `AC-OFFICE-REMOTE-DOCKER-002.1` to `.3`, `.7` | [Launch resolution](#launch-resolution) |
| `AC-OFFICE-REMOTE-DOCKER-002.4` | [Skills and instructions](#skills-and-instructions) |
| `AC-OFFICE-REMOTE-DOCKER-002.5`, `.8` | [Kandev API access](#kandev-api-access) |
| `AC-OFFICE-REMOTE-DOCKER-002.6` | [Failure and recovery](#failure-and-recovery) |

## Data and contracts

`service.ExecutorConfig` gains one optional field:

```json
{"type": "remote_docker", "executor_profile_id": "<profile id>"}
```

Agent `executor_preference` and project `executor_config` already store this JSON
in text columns, so no schema migration is necessary. Configuration export,
import, and sync already carry the JSON unchanged.

`OnboardingCompleteRequest` gains the optional `executorProfileId` field.
`executorPreference` remains the type string. Onboarding encodes both values with
`encoding/json` instead of string formatting.

## Launch resolution

`ResolveExecutor` keeps its precedence. It returns a whole `ExecutorConfig` from
one source, so a profile cannot combine with the type from another source.

For `remote_docker`, the scheduler sets `LaunchContext.ExecutorProfileID` and
leaves `ExecutorID` empty. The orchestrator then uses its existing
`profileParentExecutorConfig` path, which loads the parent executor and applies
the profile. Other types keep their current mapping.

A run without a task does not pass through the orchestrator.
`officeRunSessionLauncher` currently copies the type into the runtime
`LaunchRequest`, without connection metadata. The orchestrator executor exposes
its profile resolution through a narrow interface, and the launcher uses the
resolved type, executor configuration, metadata, scripts, environment, and
authentication mode. This keeps one implementation of profile application.

The first task of a new workspace and a run without a task can have no
repository. For such a launch, the managed clone line of the Docker prepare
script becomes the creation of `/workspace`. Local Docker shares this behavior.
A named repository without a reachable origin keeps its clone, so the launch
fails with the Git error instead of starting in an empty workspace.

## Skills and instructions

The skill deployer currently treats `remote_docker` as local and writes to the
backend filesystem. The remote container cannot see those files.

`remote_docker` changes to manifest delivery, as Kubernetes and Sprites already
use. The executor writes the manifest with the Docker Engine archive API. Skills
go under the project skill directory in `/workspace`. Instructions go under
`/root/.kandev/runtime/<workspace>/instructions/<agent>`, and
`instructionsDirForExecutor` returns the same path to the prompt builder.

Delivery occurs after the prepare script completes and before the agent process
starts. An earlier write would make `/workspace` non-empty and prevent the
clone. A reused container receives the current manifest before each agent start,
and stale Kandev-managed skills are removed. Path checks reject traversal and
unsafe slugs. No file is written to the remote host filesystem.

## Kandev API access

Office agents call Kandev through `agentctl kandev`, which uses HTTP. Office sets
`KANDEV_API_URL` to a loopback address, which inside a remote container refers to
the container.

The backend already opens the agent stream to the container's `agentctl`. MCP
requests travel to the backend on that stream. The Office command line uses the
same stream through a relay:

1. The create-instance request sets `office_api_relay` for an Office session on
   `remote_docker`.
2. `agentctl` serves `/office-relay/*path` on the instance port and sets the
   agent's `KANDEV_API_URL` to that loopback route.
3. The relay sends method, path, content type, run ID, authorization, and body as
   one request on the stream.
4. The backend validates the request, calls its own loopback API, and returns
   the status, content type, and body.

The container needs no route to the backend. `KANDEV_CLI` is
`/usr/local/bin/agentctl`. An older helper ignores the field, but every launch and
restart delivers the current helper.

The backend enforces the trust boundary because the container controls the relay
input. It requires a valid agent JWT whose agent matches the execution, and a
clean path below `/api/v1/office/` or a task document path. This check is
necessary because the API can be unauthenticated on a single-user installation.
The loopback request then passes normal route authorization. Request and
response bodies are limited to 10 MiB, and logs omit the payload.

## Validation and security

An `ExecutorProfileValidator` interface, implemented over the task service,
checks that the profile exists, that its parent type is `remote_docker`, and that
both rows are shared. Office runs are autonomous and have no interactive caller,
so owned profiles are not eligible.

Onboarding, agent, and project writes call the validator before persistence. The
scheduler calls it again before launch. That second check also covers imported
or synchronized configuration and a profile whose ownership changed.

Agent-originated runtime actions reject an `executor_profile_id` supplied in
input. `inheritCallerExecutorPreference` continues to copy the caller's complete
preference. Responses contain only the profile ID, never connection data.

## Frontend

A shared `OfficeExecutorField` replaces the separate type selectors in the setup
wizard, agent creation, agent configuration, project creation, and project
configuration. It renders the type and, for Remote Docker, a profile selector.

The profiles come from the executor settings state, filtered to shared profiles
of type `remote_docker`. Loading state does not report missing profiles. The
settings link opens in a new tab so that wizard input is not lost, and the
existing executor profile events update the list.

The wizard keeps Local Docker and Sprites disabled. Project forms hide the image
input for Remote Docker because the profile owns the image. Changing from Remote
Docker to another type clears the profile. All new copy uses i18next in every
supported locale.

## Failure and recovery

| Condition | Result |
| --- | --- |
| Invalid profile on save | HTTP 400 and no change |
| Missing or ineligible profile at launch | Run failure that names the cause |
| Type `remote_docker` saved without a profile | Run failure that asks for a profile |
| Relay request that fails validation | HTTP 403 to the command line, no API call |
| Agent stream unavailable | The command line reports a gateway error |
| Manifest delivery failure | Launch failure, using the normal container cleanup |
| SSH, trust, or Docker failure | Existing remote Docker cause |

Launch failures use the existing Office run failure and retry handling. No path
falls back to a local executor.

## Observability

The `adapter.invoke` run event records `executor_profile_id` with the existing
`executor_type`. Logs do not include the host, credentials, or manifest content.
