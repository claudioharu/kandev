"use client";

import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Label } from "@kandev/ui/label";
import { controlSizingClassName } from "@kandev/ui/control-sizing";
import { Combobox, type ComboboxOption } from "@/components/combobox";
import { useExecutorCatalogue } from "@/hooks/domains/settings/use-executor-catalogue";
import { useTouchDrawer } from "@/hooks/use-compact-task-chrome";
import { getExecutorIcon } from "@/lib/executor-icons";
import {
  LOCAL_EXECUTOR_TYPE,
  REMOTE_DOCKER_EXECUTOR_TYPE,
  resolveSelectedProfile,
  sharedRemoteDockerProfiles,
  type OfficeExecutorSelection,
  type RemoteDockerProfileOption,
} from "./office-executor-options";
import { useOfficeExecutorTypes } from "./use-office-executor-types";

const INHERIT_VALUE = "__inherit__";
const TRIGGER_CLASS = controlSizingClassName(
  "standard",
  "mt-1 border border-input rounded-md px-3",
);

type OfficeExecutorFieldProps = {
  selection: OfficeExecutorSelection;
  onChange: (selection: OfficeExecutorSelection) => void;
  label: string;
  hint?: string;
  /** Adds an option that clears the preference. */
  inheritLabel?: string;
  /** Limits the choice to the executors that a new workspace can start with. */
  startupOnly?: boolean;
};

function ExecutorOptionLabel({
  type,
  label,
  reason,
}: {
  type?: string;
  label: string;
  reason?: string;
}) {
  const Icon = type ? getExecutorIcon(type === LOCAL_EXECUTOR_TYPE ? "local" : type) : null;
  return (
    <span className="flex min-w-0 flex-1 items-center gap-2">
      {Icon && <Icon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />}
      <span className="min-w-0 flex-1">
        <span className="block truncate">{label}</span>
        {reason && <span className="block text-xs whitespace-normal">{reason}</span>}
      </span>
    </span>
  );
}

function useExecutorTypeOptions(
  { inheritLabel, startupOnly }: Pick<OfficeExecutorFieldProps, "inheritLabel" | "startupOnly">,
  hasProfiles: boolean,
  loaded: boolean,
): ComboboxOption[] {
  const { t } = useTranslation();
  const types = useOfficeExecutorTypes();

  function disabledReason(type: string): string | undefined {
    if (type === REMOTE_DOCKER_EXECUTOR_TYPE) {
      if (hasProfiles) return undefined;
      return loaded
        ? t("office:noSharedRemoteDockerProfile")
        : t("office:loadingRemoteDockerProfiles");
    }
    if (startupOnly && type !== LOCAL_EXECUTOR_TYPE) return t("office:executorComingSoon");
    return undefined;
  }

  const options = types.map((type): ComboboxOption => {
    const reason = disabledReason(type.id);
    return {
      value: type.id,
      label: type.label,
      description: type.description,
      disabled: reason !== undefined,
      renderLabel: () => <ExecutorOptionLabel type={type.id} label={type.label} reason={reason} />,
      renderTriggerLabel: () => <ExecutorOptionLabel type={type.id} label={type.label} />,
    };
  });
  return inheritLabel ? [{ value: INHERIT_VALUE, label: inheritLabel }, ...options] : options;
}

export function OfficeExecutorField({
  selection,
  onChange,
  label,
  hint,
  inheritLabel,
  startupOnly,
}: OfficeExecutorFieldProps) {
  const { t } = useTranslation();
  const typeId = useId();
  const touch = useTouchDrawer();
  const { executors, loaded } = useExecutorCatalogue();
  const profiles = sharedRemoteDockerProfiles(executors);
  const options = useExecutorTypeOptions(
    { inheritLabel, startupOnly },
    profiles.length > 0,
    loaded,
  );
  const value = selection.type || (inheritLabel ? INHERIT_VALUE : LOCAL_EXECUTOR_TYPE);
  const description = options.find((option) => option.value === value)?.description;
  const help = hint ?? description;

  // The combobox reports an empty value when the current option is chosen again.
  const handleTypeChange = (next: string) => {
    if (!next) return;
    onChange({ type: next === INHERIT_VALUE ? "" : next, profileId: "" });
  };

  return (
    <div className="space-y-3">
      <div>
        <Label htmlFor={typeId}>{label}</Label>
        <Combobox
          triggerId={typeId}
          testId="office-executor-type"
          options={options}
          value={value}
          onValueChange={handleTypeChange}
          placeholder={t("office:selectExecutor")}
          showSearch={false}
          touchTarget={touch}
          popoverPortal
          drawerTitle={touch ? label : undefined}
          triggerClassName={TRIGGER_CLASS}
        />
        {help && <p className="text-xs text-muted-foreground mt-1">{help}</p>}
        {loaded && profiles.length === 0 && (
          <a
            href="/settings/executors"
            target="_blank"
            rel="noreferrer"
            className="mt-1 inline-flex items-center text-xs text-primary underline underline-offset-4 cursor-pointer max-md:min-h-11 [@media(pointer:coarse)]:min-h-11"
          >
            {t("office:setUpARemoteDockerProfile")}
          </a>
        )}
      </div>
      {selection.type === REMOTE_DOCKER_EXECUTOR_TYPE && (
        <RemoteDockerProfileField
          profileId={selection.profileId}
          profiles={profiles}
          loaded={loaded}
          touch={touch}
          onChange={(profileId) => onChange({ type: selection.type, profileId })}
        />
      )}
    </div>
  );
}

function RemoteDockerProfileField({
  profileId,
  profiles,
  loaded,
  touch,
  onChange,
}: {
  profileId: string;
  profiles: RemoteDockerProfileOption[];
  loaded: boolean;
  touch: boolean;
  onChange: (profileId: string) => void;
}) {
  const { t } = useTranslation();
  const fieldId = useId();
  const messageId = useId();
  const selected = resolveSelectedProfile(profileId, profiles, loaded);
  const messages = {
    none: t("office:selectAProfileToContinue"),
    loading: t("office:loadingRemoteDockerProfiles"),
    unavailable: t("office:remoteDockerProfileUnavailable"),
    available: null,
  };
  const message = messages[selected.status];
  const label = t("office:remoteDockerProfile");

  return (
    <div>
      <Label htmlFor={fieldId}>{label}</Label>
      <Combobox
        triggerId={fieldId}
        testId="office-executor-profile"
        ariaDescribedBy={message ? messageId : undefined}
        options={profiles.map((profile) => ({ value: profile.id, label: profile.name }))}
        value={profileId}
        onValueChange={(next) => next && onChange(next)}
        placeholder={
          selected.status === "unavailable"
            ? t("office:unavailableProfile")
            : t("office:selectAProfile")
        }
        loading={!loaded}
        showSearch={profiles.length > 5}
        touchTarget={touch}
        popoverPortal
        drawerTitle={touch ? label : undefined}
        triggerClassName={TRIGGER_CLASS}
      />
      {message && (
        <p
          id={messageId}
          role="status"
          className={`text-xs mt-1 ${selected.status === "unavailable" ? "text-destructive" : "text-muted-foreground"}`}
        >
          {message}
        </p>
      )}
    </div>
  );
}
