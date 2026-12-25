"use client";

import { useState } from "react";
import { Input } from "@kandev/ui/input";
import { Label } from "@kandev/ui/label";
import { Badge } from "@kandev/ui/badge";
import { useAppStore } from "@/components/state-provider";
import { AgentSelector } from "@/components/task-create-dialog-selectors";
import type { AgentProfileOption } from "@/lib/state/slices/settings/types";
import { OfficeExecutorField } from "@/components/office/office-executor-field";
import { ToggleGroup, ToggleGroupItem } from "@kandev/ui/toggle-group";
import type { Tier } from "@/lib/state/slices/office/types";
import { seedTier } from "./seed-tier-mapping";
import {
  CreateProfileButton,
  CreateProfilePanel,
  useSelectableProfileOptions,
} from "./agent-profile-setup-controls";
import { Trans, useTranslation } from "react-i18next";
import { TIER_NAME_KEYS } from "../lib/label-keys";
import { controlSizingClassName } from "@kandev/ui/control-sizing";

type ProfileSelectOption = ReturnType<typeof useSelectableProfileOptions>["profileOptions"][number];

type StepAgentProps = {
  agentName: string;
  agentProfileId: string;
  executorPreference: string;
  executorProfileId: string;
  defaultTier?: Tier;
  agentProfiles: AgentProfileOption[];
  onChange: (patch: {
    agentName?: string;
    agentProfileId?: string;
    executorPreference?: string;
    executorProfileId?: string;
    defaultTier?: Tier;
  }) => void;
  onAgentProfilesChange?: (profiles: AgentProfileOption[]) => void;
};

export function StepAgent({
  agentName,
  agentProfileId,
  executorPreference,
  executorProfileId,
  defaultTier,
  agentProfiles,
  onChange,
  onAgentProfilesChange,
}: StepAgentProps) {
  const { t } = useTranslation();
  const settingsAgents = useAppStore((s) => s.settingsAgents.items);
  const setAgentProfiles = useAppStore((s) => s.setAgentProfiles);

  const { sortedProfiles, profileOptions } = useSelectableProfileOptions(agentProfiles);

  const selectedProfile = sortedProfiles.find((p) => p.id === agentProfileId);
  const [showCreate, setShowCreate] = useState(profileOptions.length === 0);

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold">{t("office:createYourCoordinatorAgent")}</h2>
        <p className="text-sm text-muted-foreground mt-1">
          {t("office:theCoordinatorManagesOtherAgentsDelegates")}
        </p>
      </div>
      <div className="space-y-4">
        <div>
          <Label htmlFor="agent-name">{t("office:agentName")}</Label>
          <Input
            id="agent-name"
            value={agentName}
            onChange={(e) => onChange({ agentName: e.target.value })}
            placeholder="CEO"
            className="mt-1"
            autoFocus
          />
        </div>
        <div>
          <ProfileSelectorSection
            showCreate={showCreate}
            profileOptions={profileOptions}
            agentProfileId={agentProfileId}
            selectedProfile={selectedProfile}
            onChange={onChange}
            onCreateClick={() => setShowCreate(true)}
          />
          {showCreate && (
            <CreateProfilePanel
              settingsAgents={settingsAgents}
              wizardProfiles={agentProfiles}
              canCancel={profileOptions.length > 0}
              setAgentProfiles={setAgentProfiles}
              onAgentProfilesChange={onAgentProfilesChange}
              onProfileSaved={(profileId) => onChange({ agentProfileId: profileId })}
              onClose={() => setShowCreate(false)}
            />
          )}
        </div>
        <OfficeExecutorField
          label={t("office:executorPreference")}
          selection={{ type: executorPreference, profileId: executorProfileId }}
          startupOnly
          onChange={(selection) =>
            onChange({
              executorPreference: selection.type,
              executorProfileId: selection.profileId,
            })
          }
        />
        <TierIndicator
          selectedProfile={selectedProfile}
          defaultTier={defaultTier}
          onChange={(t) => onChange({ defaultTier: t })}
        />
      </div>
    </div>
  );
}

function ProfileSelectorSection({
  showCreate,
  profileOptions,
  agentProfileId,
  selectedProfile,
  onChange,
  onCreateClick,
}: {
  showCreate: boolean;
  profileOptions: ProfileSelectOption[];
  agentProfileId: string;
  selectedProfile: AgentProfileOption | undefined;
  onChange: StepAgentProps["onChange"];
  onCreateClick: () => void;
}) {
  const { t } = useTranslation();
  return (
    <>
      <Label>{t("office:cliAgentProfile")}</Label>
      {!showCreate && (
        <AgentSelector
          options={profileOptions}
          value={agentProfileId}
          onValueChange={(v) => onChange({ agentProfileId: v })}
          disabled={profileOptions.length === 0}
          placeholder={t("office:selectAnAgentProfile")}
          triggerClassName={controlSizingClassName(
            "standard",
            "mt-1 border border-input rounded-md px-3",
          )}
        />
      )}
      {!showCreate && (
        <ProfilePickerHint
          hasProfiles={profileOptions.length > 0}
          selected={selectedProfile}
          onCreateClick={onCreateClick}
        />
      )}
    </>
  );
}

function TierIndicator({
  selectedProfile,
  defaultTier,
  onChange,
}: {
  selectedProfile: AgentProfileOption | undefined;
  defaultTier?: Tier;
  onChange: (t: Tier) => void;
}) {
  const { t } = useTranslation();
  // The label string in AgentProfileOption is "<agent display> • <profile name>"
  // — fall back to the raw label when we cannot extract a model id, since the
  // seed mapping only matters for the "we'll treat X as the Y tier" hint.
  const modelHint = selectedProfile?.label;
  const seeded = seedTier(selectedProfile?.agent_id, modelHint);
  const value: Tier = defaultTier ?? seeded;
  return (
    <div>
      <Label>{t("office:workspaceDefaultTier")}</Label>
      {/*
        One sentence, one key. Splitting it into "We'll treat" + a model chip +
        " as the " + a tier id + " tier for " freezes English word order, and the
        tier arrived as a raw wire value (`frontier`) doubling as display copy.
        The tier now travels as a translated name resolved from TIER_NAME_KEYS.
      */}
      <p className="text-xs text-muted-foreground mb-2">
        <Trans
          i18nKey="office:workspaceDefaultTierHint"
          values={{
            model: modelHint || t("office:yourModel"),
            tier: t(TIER_NAME_KEYS[value]),
            provider: selectedProfile?.agent_name || t("office:thisProvider"),
          }}
        >
          We&apos;ll treat <span className="font-mono">model</span> as the tier for the provider.
          Change it later in Workspace → Provider routing.
        </Trans>
      </p>
      <ToggleGroup
        type="single"
        value={value}
        onValueChange={(v) => v && onChange(v as Tier)}
        className="justify-start"
      >
        <ToggleGroupItem value="frontier" className="cursor-pointer capitalize">
          {t("office:tierFrontier")}
        </ToggleGroupItem>
        <ToggleGroupItem value="balanced" className="cursor-pointer capitalize">
          {t("office:tierBalanced")}
        </ToggleGroupItem>
        <ToggleGroupItem value="economy" className="cursor-pointer capitalize">
          {t("office:tierEconomy")}
        </ToggleGroupItem>
      </ToggleGroup>
    </div>
  );
}

function ProfilePickerHint({
  hasProfiles,
  selected,
  onCreateClick,
}: {
  hasProfiles: boolean;
  selected: AgentProfileOption | undefined;
  onCreateClick: () => void;
}) {
  const { t } = useTranslation();
  if (!hasProfiles) {
    return (
      <div className="mt-2 text-xs text-muted-foreground space-y-1">
        <p>{t("office:noCliAgentProfilesAvailableYet")}</p>
        <CreateProfileButton hasProfiles={false} onCreateClick={onCreateClick} />
      </div>
    );
  }
  return (
    <div className="mt-2 space-y-2 text-xs text-muted-foreground">
      {selected ? (
        <div className="flex items-center gap-2 flex-wrap">
          <Badge variant="secondary">{selected.agent_name}</Badge>
          {selected.cli_passthrough ? (
            <Badge variant="outline">{t("common:cliPassthrough")}</Badge>
          ) : null}
        </div>
      ) : (
        <p>{t("office:picksTheCliClientModelMode")}</p>
      )}
      <CreateProfileButton hasProfiles={hasProfiles} onCreateClick={onCreateClick} />
    </div>
  );
}
