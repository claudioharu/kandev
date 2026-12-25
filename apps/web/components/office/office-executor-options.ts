import type { Executor } from "@/lib/types/http";

export const LOCAL_EXECUTOR_TYPE = "local_pc";
export const REMOTE_DOCKER_EXECUTOR_TYPE = "remote_docker";

/** An empty `type` means the preference is inherited. */
export type OfficeExecutorSelection = { type: string; profileId: string };

export type OfficeExecutorPreference = { type?: string; executor_profile_id?: string };

export type RemoteDockerProfileOption = { id: string; name: string };

export type SelectedProfile =
  | { status: "none" | "loading" | "unavailable" }
  | { status: "available"; name: string };

/** Profiles that every workspace operator can use: neither the profile nor its executor is owned. */
export function sharedRemoteDockerProfiles(executors: Executor[]): RemoteDockerProfileOption[] {
  return executors
    .filter((executor) => executor.type === REMOTE_DOCKER_EXECUTOR_TYPE && !executor.owner_user_id)
    .flatMap((executor) => executor.profiles ?? [])
    .filter((profile) => !profile.owner_user_id)
    .map((profile) => ({ id: profile.id, name: profile.name }));
}

export function isExecutorSelectionComplete(selection: OfficeExecutorSelection): boolean {
  return selection.type !== REMOTE_DOCKER_EXECUTOR_TYPE || selection.profileId !== "";
}

export function readExecutorSelection(
  stored: OfficeExecutorPreference | Record<string, unknown> | undefined,
): OfficeExecutorSelection {
  const type = stored?.type;
  const profileId = stored?.executor_profile_id;
  return {
    type: typeof type === "string" ? type : "",
    profileId: typeof profileId === "string" ? profileId : "",
  };
}

/** The profile belongs to the Remote Docker type, so it is never stored with another type. */
export function buildExecutorPreference(
  selection: OfficeExecutorSelection,
): OfficeExecutorPreference | undefined {
  if (!selection.type) return undefined;
  if (selection.type !== REMOTE_DOCKER_EXECUTOR_TYPE) return { type: selection.type };
  return { type: selection.type, executor_profile_id: selection.profileId };
}

export function resolveSelectedProfile(
  profileId: string,
  profiles: RemoteDockerProfileOption[],
  loaded: boolean,
): SelectedProfile {
  if (!profileId) return { status: "none" };
  const profile = profiles.find((candidate) => candidate.id === profileId);
  if (profile) return { status: "available", name: profile.name };
  return { status: loaded ? "unavailable" : "loading" };
}
