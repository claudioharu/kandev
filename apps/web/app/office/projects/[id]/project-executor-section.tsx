"use client";

import { useState, useCallback } from "react";
import { Button } from "@kandev/ui/button";
import { Input } from "@kandev/ui/input";
import { Label } from "@kandev/ui/label";
import { IconDeviceFloppy } from "@tabler/icons-react";
import { toast } from "@/lib/toast/sonner";
import { updateProject } from "@/lib/api/domains/office-api";
import { useAppStore } from "@/components/state-provider";
import type { Project } from "@/lib/state/slices/office/types";
import { useTranslation } from "react-i18next";
import { OfficeExecutorField } from "@/components/office/office-executor-field";
import {
  buildExecutorPreference,
  isExecutorSelectionComplete,
  readExecutorSelection,
  type OfficeExecutorSelection,
} from "@/components/office/office-executor-options";

const LOCAL_DOCKER = "local_docker";

type ProjectExecutorSectionProps = {
  project: Project;
};

function ContainerFields({
  image,
  memoryMb,
  cpuCores,
  onImageChange,
  onMemoryChange,
  onCpuChange,
}: {
  image: string;
  memoryMb: string;
  cpuCores: string;
  onImageChange: (v: string) => void;
  onMemoryChange: (v: string) => void;
  onCpuChange: (v: string) => void;
}) {
  const { t } = useTranslation();
  return (
    <>
      <div className="space-y-1">
        <Label className="text-xs">{t("office:dockerImage")}</Label>
        <Input
          placeholder={t("office:dockerImageExample")}
          value={image}
          onChange={(e) => onImageChange(e.target.value)}
        />
      </div>
      <div className="grid grid-cols-2 gap-3">
        <div className="space-y-1">
          <Label className="text-xs">{t("office:memoryMb")}</Label>
          <Input
            type="number"
            placeholder="4096"
            value={memoryMb}
            onChange={(e) => onMemoryChange(e.target.value)}
          />
        </div>
        <div className="space-y-1">
          <Label className="text-xs">{t("office:cpuCores")}</Label>
          <Input
            type="number"
            placeholder="2"
            value={cpuCores}
            onChange={(e) => onCpuChange(e.target.value)}
          />
        </div>
      </div>
    </>
  );
}

type ContainerSettings = { image: string; memoryMb: string; cpuCores: string };

// The executor profile owns these settings for Remote Docker.
function buildConfig(
  executor: OfficeExecutorSelection,
  container: ContainerSettings,
): Record<string, unknown> {
  const config: Record<string, unknown> = { ...buildExecutorPreference(executor) };
  if (executor.type !== LOCAL_DOCKER) return config;
  if (container.image) config.image = container.image;
  if (container.memoryMb || container.cpuCores) {
    const limits: Record<string, number> = {};
    if (container.memoryMb) limits.memory_mb = parseInt(container.memoryMb, 10);
    if (container.cpuCores) limits.cpu_cores = parseInt(container.cpuCores, 10);
    config.resource_limits = limits;
  }
  return config;
}

export function ProjectExecutorSection({ project }: ProjectExecutorSectionProps) {
  const { t } = useTranslation();
  const updateProjectStore = useAppStore((s) => s.updateProject);
  const config = project.executorConfig ?? {};

  const [executor, setExecutor] = useState(() => readExecutorSelection(config));
  const [image, setImage] = useState((config.image as string) ?? "");
  const [memoryMb, setMemoryMb] = useState(
    String((config.resource_limits as Record<string, number>)?.memory_mb ?? ""),
  );
  const [cpuCores, setCpuCores] = useState(
    String((config.resource_limits as Record<string, number>)?.cpu_cores ?? ""),
  );
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);

  const handleSave = useCallback(async () => {
    setSaving(true);
    try {
      const newConfig = buildConfig(executor, { image, memoryMb, cpuCores });
      await updateProject(project.id, { executorConfig: newConfig });
      updateProjectStore(project.workspaceId, project.id, { executorConfig: newConfig });
      setDirty(false);
      toast.success(t("office:executorConfigurationSaved"));
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : t("office:failedToSaveExecutorConfiguration"),
      );
    } finally {
      setSaving(false);
    }
  }, [executor, image, memoryMb, cpuCores, project.id, updateProjectStore, project.workspaceId]);

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-sm font-semibold">{t("office:executorConfiguration")}</h2>
          <p className="text-xs text-muted-foreground mt-0.5">
            {t("office:howAgentSessionsRunForThis")}
          </p>
        </div>
        {dirty && (
          <Button
            size="sm"
            variant="outline"
            onClick={handleSave}
            disabled={saving || !isExecutorSelectionComplete(executor)}
            className="cursor-pointer"
          >
            <IconDeviceFloppy className="h-3.5 w-3.5 mr-1" />
            {t("common:save")}
          </Button>
        )}
      </div>

      <div className="space-y-3">
        <OfficeExecutorField
          label={t("office:type")}
          inheritLabel={t("office:inheritFromWorkspace")}
          selection={executor}
          onChange={(selection) => {
            setExecutor(selection);
            setDirty(true);
          }}
        />
        {executor.type === LOCAL_DOCKER && (
          <ContainerFields
            image={image}
            memoryMb={memoryMb}
            cpuCores={cpuCores}
            onImageChange={(v) => {
              setImage(v);
              setDirty(true);
            }}
            onMemoryChange={(v) => {
              setMemoryMb(v);
              setDirty(true);
            }}
            onCpuChange={(v) => {
              setCpuCores(v);
              setDirty(true);
            }}
          />
        )}
      </div>
    </div>
  );
}
