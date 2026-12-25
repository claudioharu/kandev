import { expect, type Page } from "@playwright/test";
import type { ApiClient } from "./api-client";
import type { OfficeApiClient } from "./office-api-client";

const EXECUTOR_TYPE = "office-executor-type";
const EXECUTOR_PROFILE = "office-executor-profile";

/** Seeds a shared remote Docker profile. The host is never contacted. */
export async function seedRemoteDockerProfile(apiClient: ApiClient, name: string) {
  const executor = await apiClient.createExecutor(`${name} target`, "remote_docker", {
    ssh_host: "remote-docker.invalid",
    ssh_port: "22",
    ssh_user: "kandev",
    ssh_identity_source: "agent",
    ssh_host_fingerprint: "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
  });
  const profile = await apiClient.createExecutorProfile(executor.id, {
    name,
    config: { image_tag: "kandev-e2e:unused" },
  });
  return {
    profileId: profile.id,
    remove: async () => {
      await apiClient.deleteExecutorProfile(profile.id).catch(() => undefined);
      await apiClient.deleteExecutor(executor.id);
    },
  };
}

export async function openCoordinatorStep(page: Page, workspaceName: string) {
  await page.goto("/office/setup?mode=new");
  await page.getByLabel("Workspace name").fill(workspaceName);
  await page.getByRole("button", { name: /next/i }).click();
  await expect(page.getByRole("heading", { name: "Setup tier agent profiles" })).toBeVisible();
  await page.getByRole("button", { name: /next/i }).click();
  await expect(page.getByRole("heading", { name: "Create your coordinator agent" })).toBeVisible();
}

export function executorControls(page: Page) {
  return {
    type: page.getByTestId(EXECUTOR_TYPE),
    profile: page.getByTestId(EXECUTOR_PROFILE),
    remoteDocker: page.getByRole("option", { name: /Remote Docker/ }),
    next: page.getByRole("button", { name: /next/i }),
    setupLink: page.getByRole("link", { name: /Set up a Remote Docker profile/ }),
  };
}

const RUNTIME_REPORT = /OFFICE_RUNTIME_OK skill=(kandev-\S+) host=(\S+)/;
export const OFFICE_RUNTIME_DIRECTIVE = "e2e:office_scenario(office-runtime)";

type RuntimeReport = { skill: string; host: string };

function parseRuntimeReport(bodies: string[]): RuntimeReport | null {
  for (const body of bodies) {
    const match = RUNTIME_REPORT.exec(body);
    if (match) return { skill: match[1], host: match[2] };
  }
  return null;
}

async function waitForReport(
  read: () => Promise<string[]>,
  message: string,
): Promise<RuntimeReport> {
  let report: RuntimeReport | null = null;
  await expect
    .poll(
      async () => {
        report = parseRuntimeReport(await read());
        return report !== null;
      },
      { timeout: 180_000, intervals: [500, 1_000, 2_000], message },
    )
    .toBe(true);
  return report!;
}

/** Waits for the comment that the agent added from inside its runtime. */
export function waitForTaskRuntimeReport(officeApi: OfficeApiClient, taskId: string) {
  return waitForReport(async () => {
    const { comments } = (await officeApi.listTaskComments(taskId)) as {
      comments?: Array<{ body?: string }>;
    };
    return (comments ?? []).map((comment) => comment.body ?? "");
  }, `Waiting for the agent's comment on task ${taskId}`);
}

/** Waits for the memory that a run without a task wrote from its runtime. */
export function waitForTasklessRuntimeReport(officeApi: OfficeApiClient, agentId: string) {
  return waitForReport(async () => {
    const { memory } = await officeApi.listAgentMemory(agentId);
    return (memory ?? [])
      .filter((entry) => entry.key === "office-runtime")
      .map((entry) => entry.content);
  }, `Waiting for the memory written by agent ${agentId}`);
}
