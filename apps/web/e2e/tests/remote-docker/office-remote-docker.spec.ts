import { execFileSync } from "node:child_process";
import { test, expect } from "../../fixtures/remote-docker-test-base";
import { OfficeApiClient } from "../../helpers/office-api-client";
import {
  executorControls,
  OFFICE_RUNTIME_DIRECTIVE,
  openCoordinatorStep,
  waitForTasklessRuntimeReport,
  waitForTaskRuntimeReport,
} from "../../helpers/office-remote-docker";

function containerHostname(containerId: string): string {
  return execFileSync("docker", ["inspect", "-f", "{{.Config.Hostname}}", containerId], {
    encoding: "utf8",
  }).trim();
}

test.describe("Office coordinator on Remote Docker", () => {
  // @covers AC-OFFICE-REMOTE-DOCKER-001.1
  // @covers AC-OFFICE-REMOTE-DOCKER-002.1
  // @covers AC-OFFICE-REMOTE-DOCKER-002.2
  // @covers AC-OFFICE-REMOTE-DOCKER-002.4
  // @covers AC-OFFICE-REMOTE-DOCKER-002.5
  test("runs the first task and a taskless routine in the selected container", async ({
    testPage,
    apiClient,
    backend,
    seedData,
  }) => {
    test.setTimeout(600_000);
    const officeApi = new OfficeApiClient(backend.baseUrl, backend.ensureReady);
    const workspaceName = `Remote Office ${Date.now().toString(36)}`;

    await openCoordinatorStep(testPage, workspaceName);
    const controls = executorControls(testPage);
    await controls.type.click();
    await controls.remoteDocker.click();
    await controls.profile.click();
    await testPage.getByRole("option", { name: "E2E Remote Docker" }).click();
    await controls.next.click();

    // The first task has no repository, as a new workspace has none yet.
    await testPage.getByLabel("Task title").fill("Report the runtime");
    await testPage
      .getByLabel("Description")
      .fill(`Report the runtime.\n${OFFICE_RUNTIME_DIRECTIVE}`);
    await testPage.getByRole("button", { name: /next/i }).click();
    await expect(testPage.getByRole("heading", { name: "Review and launch" })).toBeVisible();

    const completed = testPage.waitForResponse(
      (resp) => resp.url().includes("/onboarding/complete") && resp.status() === 201,
    );
    await testPage.getByRole("button", { name: "Create & Launch" }).click();
    const { workspaceId, agentId, taskId } = (await (await completed).json()) as {
      workspaceId: string;
      agentId: string;
      taskId: string;
    };

    try {
      const taskReport = await waitForTaskRuntimeReport(officeApi, taskId);
      const environment = await apiClient.getTaskEnvironment(taskId);
      expect(environment?.executor_type).toBe("remote_docker");
      expect(environment?.executor_profile_id).toBe(seedData.remoteDockerExecutorProfileId);
      expect(environment?.container_id).toBeTruthy();
      expect(taskReport.host).toBe(containerHostname(environment!.container_id!));

      const routine = await officeApi.createRoutine(workspaceId, {
        name: "Report the runtime",
        description: `Report the runtime.\n${OFFICE_RUNTIME_DIRECTIVE}`,
        assignee_agent_profile_id: agentId,
        concurrency_policy: "always_create",
      });
      const fired = await officeApi.runRoutine(routine.id as string);
      expect(fired.status, await fired.text()).toBe(200);

      // Docker names a container's host after its ID, so a run that fell back
      // to the Kandev host cannot produce this value.
      const tasklessReport = await waitForTasklessRuntimeReport(officeApi, agentId);
      expect(tasklessReport.host).toMatch(/^[0-9a-f]{12}$/);
      expect(tasklessReport.host).not.toBe(taskReport.host);
    } finally {
      await officeApi.deleteWorkspace(workspaceId, workspaceName);
    }
  });
});
