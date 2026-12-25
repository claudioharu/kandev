---
created: 2026-12-24
status: draft
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-001
  - REQ-OFFICE-REMOTE-DOCKER-002
system_design:
  - ../../specs/office/system-design/remote-docker-executor-selection.md
legacy_specs: []
---

# Implementation Plan: Office Remote Docker Executor

## Overview

Office stores only an executor type, and the setup wizard disables every type
except Local. This package stores a concrete remote Docker profile, launches
Office runs through it, delivers Office context into the container, and then
enables the option in the Office forms.

## Scope

In scope: profile selection, validation, runs with and without a task, skill and
instruction delivery, Kandev API access, five Office forms, and public
documentation.

Out of scope: Local Docker and Sprites in the wizard, and local repository
source rules.

## Technical approach

Backend launch and delivery land before the UI, so the option is never enabled
while it cannot work. See the
[system design](../../specs/office/system-design/remote-docker-executor-selection.md).

## Work orders

- [ ] [Task 01: Resolve and launch the selected profile](task-01-profile-launch.md)
- [ ] [Task 02: Deliver Office context to the container](task-02-container-context.md)
- [ ] [Task 03: Select a profile in Office forms](task-03-selection-ui.md)
- [ ] [Task 04: Verify the journey and document it](task-04-journey-docs.md)

Tasks 01 and 02 can proceed independently. Task 03 depends on 01. Task 04
depends on all three.

## ASCII UI preview

### UI-01: Executor selection, desktop and phone

Entry point: setup wizard, coordinator step. Remote Docker is selected.
Covers `AC-OFFICE-REMOTE-DOCKER-001.1`, `.2`, and `.6`.

```text
Executor preference
[ Remote Docker                              v ]
Run in a remote Docker host

Remote Docker profile
[ Select a profile                           v ]
Select a profile to continue.
```

### UI-02: Missing prerequisite

The Remote Docker option is disabled in the open list.
Covers `AC-OFFICE-REMOTE-DOCKER-001.3`.

```text
[ Local (standalone)                         v ]
| Local (standalone)                       [x] |
| Local Docker                      (disabled) |
| Sprites (remote sandbox)          (disabled) |
| Remote Docker                     (disabled) |
|   No shared Remote Docker profile exists.    |
Set up a Remote Docker profile (opens a new tab)
```

Control order, the visible reason, and the link are requirements. Spacing is
illustrative. The phone uses the same single-column order at full width, and the
reason is visible without hover. The other four forms use the same field.

## Verification strategy

Focused Go and Vitest checks prove each boundary. Task 04 owns one integrated
journey on the existing remote Docker Playwright fixture. It requires Docker and
an SSH test host, which the fixture provides.

## Risks

- The API relay crosses a trust boundary. The backend must validate each request,
  because the container controls its content.
- Runs without a task bypass the orchestrator, so partial metadata could omit a
  profile policy. Task 01 must reuse the complete resolution.
- Skill delivery must follow the clone. Task 02 checks the sequence first.
