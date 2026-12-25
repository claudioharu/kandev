---
id: "03-selection-ui"
specification_version: 1
title: "Select a profile in Office forms"
status: in_progress
wave: 2
depends_on:
  - "01-profile-launch"
  - "02-container-context"
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-OFFICE-REMOTE-DOCKER-001
acceptance_criteria:
  - AC-OFFICE-REMOTE-DOCKER-001.1
  - AC-OFFICE-REMOTE-DOCKER-001.2
  - AC-OFFICE-REMOTE-DOCKER-001.3
  - AC-OFFICE-REMOTE-DOCKER-001.4
  - AC-OFFICE-REMOTE-DOCKER-001.5
  - AC-OFFICE-REMOTE-DOCKER-001.6
system_design:
  - ../../specs/office/system-design/remote-docker-executor-selection.md
---

# Task 03: Select a profile in Office forms

## Summary

Add one shared executor field to five Office forms. It enables Remote Docker only when a shared profile exists and requires a profile.

## In scope

- Build the shared field and its eligibility rules.
- Use it in the wizard, agent, and project forms.
- Show the profile name on review and after reload.
- Add copy to every supported locale.

## Out of scope

- Enabling Local Docker or Sprites in the wizard.
- Creating executor profiles in Office.

## Acceptance

- All five forms save and restore the same type and profile pair.
- Disabled reasons are visible on desktop and phone without hover.

## ASCII UI preview

Excerpt of `UI-01`. See the [full preview](plan.md#ascii-ui-preview), including
`UI-02`. Applies to `AC-OFFICE-REMOTE-DOCKER-001.1` to `.6`.

```text
Executor preference
[ Remote Docker                              v ]
Remote Docker profile
[ Select a profile                           v ]
Select a profile to continue.
```

## Scenarios

```json
{
  "version": 1,
  "inputs": [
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
    "apps/web/e2e/tests/office/mobile-onboarding.spec.ts",
    "apps/web/e2e/tests/office/onboarding.spec.ts",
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
    "apps/web/src/locales/zh-tw/office.json"
  ],
  "scenarios": [
    {
      "id": "select-and-review",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.1",
        "AC-OFFICE-REMOTE-DOCKER-001.2",
        "AC-OFFICE-REMOTE-DOCKER-001.6"
      ],
      "setup": "one shared profile",
      "action": "select Remote Docker by keyboard, then the profile",
      "expected": "the step advances only after profile selection and review shows its name",
      "check": "pnpm --filter @kandev/web e2e:run -- tests/office/onboarding.spec.ts tests/office/mobile-onboarding.spec.ts",
      "surfaces": [
        "desktop",
        "phone"
      ],
      "owner": "03-selection-ui"
    },
    {
      "id": "missing-prerequisites",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.3"
      ],
      "setup": "no shared profile",
      "action": "open the executor list",
      "expected": "the option is disabled with the reason and a settings link",
      "check": "pnpm --filter @kandev/web e2e:run -- tests/office/onboarding.spec.ts tests/office/mobile-onboarding.spec.ts",
      "surfaces": [
        "desktop",
        "phone"
      ],
      "owner": "03-selection-ui"
    },
    {
      "id": "forms-persist",
      "ac": [
        "AC-OFFICE-REMOTE-DOCKER-001.4",
        "AC-OFFICE-REMOTE-DOCKER-001.5"
      ],
      "setup": "agent and project forms with one profile",
      "action": "save, reload, then delete the profile",
      "expected": "the name is restored, then shown as unavailable",
      "check": "pnpm --filter @kandev/web test -- office-executor-options setup-wizard create-agent-dialog agent-configuration-tab",
      "surfaces": [
        "desktop",
        "phone"
      ],
      "owner": "03-selection-ui"
    }
  ]
}
```

## Verification

Run these commands from the repository root. Each scenario names its effect.

```bash
cd apps
pnpm --filter @kandev/web test -- office-executor-options setup-wizard create-agent-dialog agent-configuration-tab
pnpm --filter @kandev/web e2e:run -- tests/office/onboarding.spec.ts tests/office/mobile-onboarding.spec.ts
pnpm --filter @kandev/web typecheck
pnpm --filter @kandev/web i18n:check
```

## Files likely touched

- `apps/web/app/office/agents/[id]/components/agent-configuration-tab.test.tsx`
- `apps/web/app/office/agents/[id]/components/agent-configuration-tab.tsx`
- `apps/web/app/office/agents/components/create-agent-dialog.tsx`
- `apps/web/app/office/projects/[id]/project-executor-section.tsx`
- `apps/web/app/office/projects/create-project-dialog.tsx`
- `apps/web/app/office/setup/setup-wizard.test.ts`
- `apps/web/app/office/setup/setup-wizard.tsx`
- `apps/web/app/office/setup/step-agent.tsx`
- `apps/web/app/office/setup/step-review.tsx`
- `apps/web/components/combobox.test.tsx`
- `apps/web/components/combobox.tsx`
- `apps/web/components/office/office-executor-field.tsx`
- `apps/web/components/office/office-executor-options.test.ts`
- `apps/web/components/office/office-executor-options.ts`
- `apps/web/components/office/use-office-executor-types.ts`
- `apps/web/e2e/tests/office/mobile-onboarding.spec.ts`
- `apps/web/e2e/tests/office/onboarding.spec.ts`
- `apps/web/hooks/domains/settings/use-executor-catalogue.ts`
- `apps/web/lib/api/domains/office-api.ts`
- `apps/web/lib/api/domains/office-extended-api.ts`
- `apps/web/lib/api/domains/office-project-normalize.test.ts`
- `apps/web/lib/api/domains/office-project-normalize.ts`
- `apps/web/lib/types/agent-profile.ts`
- `apps/web/src/locales/en/office.json`
- `apps/web/src/locales/fr/office.json`
- `apps/web/src/locales/ja/office.json`
- `apps/web/src/locales/ko/office.json`
- `apps/web/src/locales/pseudo/office.json`
- `apps/web/src/locales/pt-pt/office.json`
- `apps/web/src/locales/zh-cn/office.json`
- `apps/web/src/locales/zh-hk/office.json`
- `apps/web/src/locales/zh-tw/office.json`

## Dependencies

Tasks 01 and 02.

## Risks

- A loading profile list must not appear as an empty list.
- Dirty-field handling in agent configuration must keep type and profile together.

## Results

Implemented and verified on this machine.

- Desktop onboarding: 11 of 11 passed. Phone onboarding: 9 of 9 passed. The phone
  project dialog: 2 of 2 passed.
- Unit tests for Office, the combobox, and the Office API: 594 passed and 3
  failed. The 3 are existing date tests in `routine-detail-view.test.tsx`. They
  depend on the machine time zone and pass with `TZ=UTC`.
- Type check, lint, format, and translation checks passed.

Existing defects corrected on the way:

- Project forms sent executor, lead agent, and budget fields in a format that the
  backend ignored, so they were not saved.
- A combobox without a search field ignored the arrow keys.

### Resume

Tasks 01 and 02 must be done first. Then record the evidence and mark this order
done.
