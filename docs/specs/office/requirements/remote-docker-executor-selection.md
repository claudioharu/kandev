---
status: draft
system: office
created: 2026-12-24
owners:
  - kandev
---

# Office Remote Docker Executor Selection Requirements

## Overview

An operator can run ordinary tasks on a
[remote Docker executor](../../executors/requirements/remote-docker-executor.md),
but cannot run Office agents there. The setup wizard disables the option. Other
Office forms accept the type, but it does not identify which remote host to use,
so the launch fails.

Office owns this contract because it owns the agent and project executor
preference and the autonomous launch that consumes it. The executor system
continues to own connections, trust, images, and container lifecycle.

## Terminology

- **Remote Docker profile:** An executor profile whose parent executor has the
  type `remote_docker`.
- **Shared profile:** A profile for which neither the profile nor its parent
  executor has an assigned owner.

## Requirements

### REQ-OFFICE-REMOTE-DOCKER-001: Remote Docker selection

**Intent:** An operator shall be able to choose the exact remote Docker profile
that an Office agent or project uses.

**User story:** As an Office operator, I want to run my coordinator on a remote
Docker host, so that agent work does not run on the machine that hosts Kandev.

#### Acceptance criteria

- **AC-OFFICE-REMOTE-DOCKER-001.1:** When at least one shared remote Docker
  profile exists, the setup wizard shall let the operator select Remote Docker
  and one of those profiles.
- **AC-OFFICE-REMOTE-DOCKER-001.2:** When Remote Docker is selected without a
  profile, the form shall not advance or save, and shall identify the missing
  profile.
- **AC-OFFICE-REMOTE-DOCKER-001.3:** When no shared remote Docker profile
  exists, the Remote Docker option shall be disabled, shall state the reason, and
  shall offer navigation to executor settings.
- **AC-OFFICE-REMOTE-DOCKER-001.4:** The agent creation, agent configuration,
  project creation, and project configuration forms shall apply the same
  selection rules as the setup wizard.
- **AC-OFFICE-REMOTE-DOCKER-001.5:** After save and reload, each form and the
  wizard review step shall show the selected profile by name. When a saved
  profile no longer exists, the form shall show it as unavailable and shall not
  silently replace it.
- **AC-OFFICE-REMOTE-DOCKER-001.6:** The selection shall be operable by keyboard
  and on a phone viewport without horizontal overflow.
- **AC-OFFICE-REMOTE-DOCKER-001.7:** A write that names a missing profile, a
  profile of another executor type, or a profile that is not shared shall be
  rejected without a partial change.
- **AC-OFFICE-REMOTE-DOCKER-001.8:** An Office agent shall not select a remote
  Docker profile for itself or for another agent. An agent that it creates can
  inherit its creator's preference unchanged.

### REQ-OFFICE-REMOTE-DOCKER-002: Remote Docker launch

**Intent:** An Office run shall execute on the selected host with the same
context and Kandev access as a local Office run.

#### Acceptance criteria

- **AC-OFFICE-REMOTE-DOCKER-002.1:** When an Office run for a task resolves to a
  remote Docker profile, the system shall launch it with that profile's
  connection, image, credentials, and policies.
- **AC-OFFICE-REMOTE-DOCKER-002.2:** When an Office run has no task, the system
  shall apply the same profile as it does for a run with a task.
- **AC-OFFICE-REMOTE-DOCKER-002.3:** Agent preference shall take precedence over
  project configuration. The profile shall always come from the same source as
  the executor type.
- **AC-OFFICE-REMOTE-DOCKER-002.4:** The agent shall find its assigned skills and
  instruction files inside the container before its first prompt.
- **AC-OFFICE-REMOTE-DOCKER-002.5:** The agent shall be able to call the Kandev
  API with its run credentials from inside the container, including when Kandev
  has no address that the remote host can reach.
- **AC-OFFICE-REMOTE-DOCKER-002.6:** When the profile is absent, missing, not
  shared, or of another type, the run shall fail with that cause. It shall not run on the Kandev host instead.
- **AC-OFFICE-REMOTE-DOCKER-002.7:** Existing local preferences shall launch
  unchanged after upgrade.
- **AC-OFFICE-REMOTE-DOCKER-002.8:** Kandev API access from the container shall
  accept only the run credentials of the agent that owns the container session,
  and only the API operations that the Office command line uses. Other requests
  shall be rejected.

## Out of scope

- Enabling Local Docker or Sprites in the setup wizard.
- Creating a remote Docker profile inside the setup wizard.
- Refusing local repository sources for remote executors, which
  [the executor system](../../executors/requirements/remote-docker-executor.md)
  tracks separately.

## System design

See [Office Remote Docker Executor Selection system design](../system-design/remote-docker-executor-selection.md).
