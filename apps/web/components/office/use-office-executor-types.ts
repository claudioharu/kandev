import { useTranslation } from "react-i18next";
import { useAppStore } from "@/components/state-provider";

export type OfficeExecutorType = { id: string; label: string; description: string };

// Used until the workspace metadata is hydrated. Catalog keys, not copy: module
// scope freezes a `t()` at the boot locale. The `id`s are persisted values.
const FALLBACK_EXECUTOR_TYPES = [
  {
    id: "local_pc",
    labelKey: "office:localStandalone",
    descriptionKey: "office:runOnHostMachine",
  },
  {
    id: "local_docker",
    labelKey: "office:localDocker",
    descriptionKey: "office:runInALocalDockerContainer",
  },
  {
    id: "sprites",
    labelKey: "office:spritesRemoteSandbox",
    descriptionKey: "office:runInASpritesCloudEnvironment",
  },
  {
    id: "remote_docker",
    labelKey: "office:remoteDocker",
    descriptionKey: "office:runInARemoteDockerHost",
  },
];

export function useOfficeExecutorTypes(): OfficeExecutorType[] {
  const { t } = useTranslation();
  const meta = useAppStore((state) => state.office.meta);
  return (
    meta?.executorTypes ??
    FALLBACK_EXECUTOR_TYPES.map((type) => ({
      id: type.id,
      label: t(type.labelKey),
      description: t(type.descriptionKey),
    }))
  );
}
