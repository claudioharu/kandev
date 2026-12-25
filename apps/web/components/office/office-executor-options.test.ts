import { describe, expect, it } from "vitest";
import type { Executor, ExecutorProfile } from "@/lib/types/http";
import {
  buildExecutorPreference,
  isExecutorSelectionComplete,
  readExecutorSelection,
  resolveSelectedProfile,
  sharedRemoteDockerProfiles,
} from "./office-executor-options";

const PROFILE_ID = "profile-1";
const EXECUTOR_ID = "executor-1";
const PROFILE_NAME = "Build host";
const OWNER = "user-1";
const REMOTE_DOCKER = "remote_docker";

function profile(overrides: Partial<ExecutorProfile> = {}): ExecutorProfile {
  return {
    id: PROFILE_ID,
    executor_id: EXECUTOR_ID,
    name: PROFILE_NAME,
    prepare_script: "",
    cleanup_script: "",
    created_at: "",
    updated_at: "",
    ...overrides,
  };
}

function executor(overrides: Partial<Executor> = {}): Executor {
  return {
    id: EXECUTOR_ID,
    name: "Remote",
    type: REMOTE_DOCKER,
    status: "active",
    is_system: false,
    profiles: [profile()],
    created_at: "",
    updated_at: "",
    ...overrides,
  };
}

describe("sharedRemoteDockerProfiles", () => {
  // @covers AC-OFFICE-REMOTE-DOCKER-001.1
  it("lists profiles of shared remote Docker executors", () => {
    expect(sharedRemoteDockerProfiles([executor()])).toEqual([
      { id: PROFILE_ID, name: PROFILE_NAME },
    ]);
  });

  // @covers AC-OFFICE-REMOTE-DOCKER-001.3
  it.each([
    ["another executor type", executor({ type: "local_docker" })],
    ["an owned executor", executor({ owner_user_id: OWNER })],
    ["an owned profile", executor({ profiles: [profile({ owner_user_id: OWNER })] })],
    ["an executor without profiles", executor({ profiles: undefined })],
  ])("omits %s", (_name, item) => {
    expect(sharedRemoteDockerProfiles([item])).toEqual([]);
  });
});

describe("executor selection", () => {
  // @covers AC-OFFICE-REMOTE-DOCKER-001.2
  it("is incomplete only for Remote Docker without a profile", () => {
    expect(isExecutorSelectionComplete({ type: REMOTE_DOCKER, profileId: "" })).toBe(false);
    expect(isExecutorSelectionComplete({ type: REMOTE_DOCKER, profileId: PROFILE_ID })).toBe(true);
    expect(isExecutorSelectionComplete({ type: "local_pc", profileId: "" })).toBe(true);
    expect(isExecutorSelectionComplete({ type: "", profileId: "" })).toBe(true);
  });

  // @covers AC-OFFICE-REMOTE-DOCKER-001.4
  it("round-trips the type and profile, and drops a profile of another type", () => {
    const stored = buildExecutorPreference({ type: REMOTE_DOCKER, profileId: PROFILE_ID });
    expect(stored).toEqual({ type: REMOTE_DOCKER, executor_profile_id: PROFILE_ID });
    expect(readExecutorSelection(stored)).toEqual({
      type: REMOTE_DOCKER,
      profileId: PROFILE_ID,
    });
    expect(buildExecutorPreference({ type: "local_pc", profileId: PROFILE_ID })).toEqual({
      type: "local_pc",
    });
    expect(buildExecutorPreference({ type: "", profileId: "" })).toBeUndefined();
    expect(readExecutorSelection(undefined)).toEqual({ type: "", profileId: "" });
  });
});

describe("resolveSelectedProfile", () => {
  const profiles = [{ id: PROFILE_ID, name: PROFILE_NAME }];

  // @covers AC-OFFICE-REMOTE-DOCKER-001.5
  it("distinguishes a loading catalogue from a deleted profile", () => {
    expect(resolveSelectedProfile("", profiles, true)).toEqual({ status: "none" });
    expect(resolveSelectedProfile(PROFILE_ID, profiles, true)).toEqual({
      status: "available",
      name: PROFILE_NAME,
    });
    expect(resolveSelectedProfile("gone", profiles, false)).toEqual({ status: "loading" });
    expect(resolveSelectedProfile("gone", profiles, true)).toEqual({ status: "unavailable" });
  });
});
