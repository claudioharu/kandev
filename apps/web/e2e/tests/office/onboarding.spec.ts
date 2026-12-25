import { test, expect } from "../../fixtures/office-fixture";
import { officeTopbarTitle } from "../../helpers/office-topbar";
import {
  executorControls,
  openCoordinatorStep,
  seedRemoteDockerProfile,
} from "../../helpers/office-remote-docker";

test.describe("Onboarding", () => {
  test("onboarding state reflects completed after setup", async ({ officeApi, officeSeed }) => {
    const state = await officeApi.getOnboardingState();
    const s = state as { completed: boolean; workspaceId?: string; ceoAgentId?: string };
    expect(s.completed).toBe(true);
    expect(s.workspaceId).toBeTruthy();
    expect(s.ceoAgentId).toBeTruthy();
    expect(s.ceoAgentId).toBe(officeSeed.agentId);
    expect(s.workspaceId).toBe(officeSeed.workspaceId);
  });

  test("setup page redirects to dashboard when already completed", async ({
    testPage,
    officeSeed: _,
  }) => {
    await testPage.goto("/office/setup");
    // Backend sees onboarding as completed → SSR redirects to /office
    await expect(testPage).toHaveURL(/\/office$/, { timeout: 10_000 });
  });

  test("setup page with mode=new shows wizard when already completed", async ({
    testPage,
    officeSeed: _,
  }) => {
    await testPage.goto("/office/setup?mode=new");
    await expect(testPage).toHaveURL(/\/office\/setup\?mode=new/, { timeout: 10_000 });
    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible({
      timeout: 10_000,
    });
  });

  test("first task step is prefilled with the workspace setup brief", async ({
    testPage,
    officeSeed: _,
  }) => {
    await testPage.goto("/office/setup?mode=new");
    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();
    await expect(
      testPage.getByRole("heading", { name: "Setup tier agent profiles" }),
    ).toBeVisible();
    await expect(testPage.getByText("Agent tier profiles")).toBeVisible();
    await expect(testPage.getByRole("button", { name: "Frontier tier usage" })).toBeVisible();
    await expect(testPage.getByRole("button", { name: "Balanced tier usage" })).toBeVisible();
    await expect(testPage.getByRole("button", { name: "Economy tier usage" })).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();

    await expect(
      testPage.getByRole("heading", { name: "Create your coordinator agent" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();

    await expect(
      testPage.getByRole("heading", { name: "Give your CEO something to do" }),
    ).toBeVisible();
    await expect(testPage.getByLabel("Task title")).toHaveValue("Setup Workspace");
    await expect(testPage.getByLabel("Description")).toHaveValue(
      /Create one project per repository/,
    );
    await expect(testPage.getByLabel("Description")).toHaveValue(/Create the agent team/);
    await expect(testPage.getByLabel("Description")).toHaveValue(/proposed plan/);
    await expect(testPage.getByLabel("Description")).toHaveValue(/Wait for the human to approve/);
  });

  test('"New office workspace" opens setup and close returns to homepage', async ({
    testPage,
    officeSeed: _,
  }) => {
    await testPage.goto("/office");
    // The unified AppSidebar overhaul folded the workspace switcher into a
    // dropdown in the sidebar header. New office workspace is a menu item
    // inside that dropdown, reached by opening the picker via its
    // `sidebar-workspace-trigger` button.
    await testPage.getByTestId("sidebar-workspace-trigger").click();
    await testPage.getByRole("menuitem", { name: "New office workspace" }).click();
    await expect(testPage).toHaveURL(/\/office\/setup\?mode=new/, { timeout: 10_000 });
    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible({
      timeout: 10_000,
    });

    await testPage.getByRole("button", { name: "Cancel" }).click();
    // Cancelling lands on home, and home for an active Office workspace is the
    // Office dashboard — `/` redirects there rather than rendering a kanban
    // board for a workspace that has none.
    await expect(testPage).toHaveURL(/\/office(\?|$)/, { timeout: 10_000 });
  });

  test("cancel button returns to homepage when adding a new workspace", async ({
    testPage,
    officeSeed: _,
  }) => {
    await testPage.goto("/office/setup?mode=new");
    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible();

    await testPage.getByRole("button", { name: "Cancel" }).click();

    // Cancelling lands on home, and home for an active Office workspace is the
    // Office dashboard — `/` redirects there rather than rendering a kanban
    // board for a workspace that has none.
    await expect(testPage).toHaveURL(/\/office(\?|$)/, { timeout: 10_000 });
  });

  test("inline CLI profile creation selects the profile for the new agent", async ({
    officeApi,
    testPage,
    officeSeed: _,
  }) => {
    test.setTimeout(90_000);
    const suffix = Date.now().toString(36);
    const workspaceName = `Inline Profile Workspace ${suffix}`;
    const profileName = `Inline E2E Profile ${suffix}`;

    await testPage.goto("/office/setup?mode=new");

    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible();
    await testPage.getByLabel("Workspace name").fill(workspaceName);
    await testPage.getByRole("button", { name: /next/i }).click();

    await expect(
      testPage.getByRole("heading", { name: "Setup tier agent profiles" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /Create a new CLI profile/i }).click();

    await expect(testPage.getByTestId("cli-flags-field")).toBeVisible();
    await expect(testPage.getByText("CLI passthrough")).toHaveCount(0);

    await testPage.getByLabel("Profile name").fill(profileName);
    await testPage.getByRole("button", { name: "Create profile" }).click();
    await expect(testPage.getByRole("button", { name: /Create a new CLI profile/i })).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();

    await expect(
      testPage.getByRole("heading", { name: "Create your coordinator agent" }),
    ).toBeVisible();
    await expect(testPage.getByTestId("agent-profile-selector")).toContainText(profileName);
    await testPage.getByRole("button", { name: /next/i }).click();

    await expect(
      testPage.getByRole("heading", { name: "Give your CEO something to do" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /skip/i }).click();

    await expect(testPage.getByRole("heading", { name: "Review and launch" })).toBeVisible();
    await expect(testPage.getByText(workspaceName)).toBeVisible();
    await expect(testPage.getByText(profileName)).toBeVisible();

    const completeResponse = testPage.waitForResponse(
      (resp) => resp.url().includes("/onboarding/complete") && resp.status() === 201,
      { timeout: 15_000 },
    );
    await testPage.locator("button:has-text('Create & Launch')").click();
    await completeResponse;

    await expect(testPage).toHaveURL(/\/office(\?|$)/, { timeout: 15_000 });
    const workspaceId = new URL(testPage.url()).searchParams.get("workspaceId");
    expect(workspaceId).toBeTruthy();
    const agentsResponse = await officeApi.listAgents(workspaceId!);
    const agents =
      (
        agentsResponse as {
          agents?: Array<{
            id?: string;
            name?: string;
          }>;
        }
      ).agents ?? [];
    const agent = agents.find((candidate) => candidate.name === "CEO") ?? agents[0];
    expect(agent?.id).toBeTruthy();

    await officeApi.deleteWorkspace(workspaceId!, workspaceName);
  });

  test("creating a second workspace via wizard selects it on dashboard", async ({
    testPage,
    officeApi,
    officeSeed: _,
    seedData,
  }) => {
    test.setTimeout(90_000);
    // First, verify the API works for creating a second workspace
    const apiResult = await officeApi.completeOnboarding({
      workspaceName: "API Second Workspace",
      taskPrefix: "API",
      agentName: "CEO",
      agentProfileId: seedData.agentProfileId,
      executorPreference: "local_pc",
    });
    expect(apiResult.workspaceId).toBeTruthy();

    await testPage.goto("/office/setup?mode=new");

    // Step 1: Workspace
    await expect(
      testPage.getByRole("heading", { name: "Set up your Office workspace" }),
    ).toBeVisible();
    await testPage.getByLabel("Workspace name").fill("UI Second Workspace");
    await testPage.getByRole("button", { name: /next/i }).click();

    // Step 2: tier profiles
    await expect(
      testPage.getByRole("heading", { name: "Setup tier agent profiles" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();

    // Step 3: Agent
    await expect(
      testPage.getByRole("heading", { name: "Create your coordinator agent" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /next/i }).click();

    // Step 4: Task (skip)
    await expect(
      testPage.getByRole("heading", { name: "Give your CEO something to do" }),
    ).toBeVisible();
    await testPage.getByRole("button", { name: /skip/i }).click();

    // Step 5: Review
    await expect(testPage.getByRole("heading", { name: "Review and launch" })).toBeVisible();
    await expect(testPage.getByText("UI Second Workspace")).toBeVisible();

    const responsePromise = testPage.waitForResponse(
      (resp) => resp.url().includes("/onboarding/complete") && resp.status() === 201,
      { timeout: 15_000 },
    );
    await testPage.locator("button:has-text('Create & Launch')").click();
    await responsePromise;

    // Redirect to dashboard with new workspace selected
    await expect(testPage).toHaveURL(/\/office(\?|$)/, { timeout: 15_000 });
    await expect(officeTopbarTitle(testPage)).toHaveText(/Dashboard/i, {
      timeout: 10_000,
    });

    await officeApi.deleteWorkspace(apiResult.workspaceId, "API Second Workspace");
    const uiWorkspaceId = new URL(testPage.url()).searchParams.get("workspaceId");
    if (uiWorkspaceId) {
      await officeApi.deleteWorkspace(uiWorkspaceId, "UI Second Workspace");
    }
  });

  // @covers AC-OFFICE-REMOTE-DOCKER-001.3
  test("explains why Remote Docker is unavailable without a shared profile", async ({
    testPage,
    officeSeed: _,
  }) => {
    await openCoordinatorStep(testPage, "No Remote Docker");
    const controls = executorControls(testPage);

    await controls.type.click();
    await expect(controls.remoteDocker).toHaveAttribute("aria-disabled", "true");
    await expect(controls.remoteDocker).toContainText("No shared Remote Docker profile exists.");
    await testPage.keyboard.press("Escape");

    await expect(controls.setupLink).toHaveAttribute("href", "/settings/executors");
    await expect(controls.setupLink).toHaveAttribute("target", "_blank");
  });

  // @covers AC-OFFICE-REMOTE-DOCKER-001.1
  // @covers AC-OFFICE-REMOTE-DOCKER-001.2
  // @covers AC-OFFICE-REMOTE-DOCKER-001.5
  // @covers AC-OFFICE-REMOTE-DOCKER-001.6
  test("selects a Remote Docker profile by keyboard and keeps it after reload", async ({
    apiClient,
    officeApi,
    testPage,
    officeSeed: _,
  }) => {
    test.setTimeout(90_000);
    const workspaceName = `Remote Docker ${Date.now().toString(36)}`;
    const remote = await seedRemoteDockerProfile(apiClient, "E2E build host");
    let workspaceId: string | null = null;
    try {
      await openCoordinatorStep(testPage, workspaceName);
      const controls = executorControls(testPage);

      await controls.type.press("Enter");
      await expect(controls.remoteDocker).toBeVisible();
      await testPage.keyboard.press("ArrowDown");
      await expect(controls.remoteDocker).toHaveAttribute("aria-selected", "true");
      await testPage.keyboard.press("Enter");
      await expect(testPage.getByText("Select a profile to continue.")).toBeVisible();
      await expect(controls.next).toBeDisabled();

      await controls.profile.press("Enter");
      await expect(testPage.getByRole("option", { name: "E2E build host" })).toBeVisible();
      await testPage.keyboard.press("ArrowDown");
      await testPage.keyboard.press("Enter");
      await expect(controls.profile).toContainText("E2E build host");
      await controls.next.click();

      await testPage.getByRole("button", { name: /skip/i }).click();
      await expect(testPage.getByRole("heading", { name: "Review and launch" })).toBeVisible();
      await expect(testPage.getByText("(E2E build host)")).toBeVisible();

      const completed = testPage.waitForResponse(
        (resp) => resp.url().includes("/onboarding/complete") && resp.status() === 201,
      );
      await testPage.locator("button:has-text('Create & Launch')").click();
      await completed;
      await expect(testPage).toHaveURL(/\/office\?workspaceId=/, { timeout: 15_000 });
      workspaceId = new URL(testPage.url()).searchParams.get("workspaceId")!;
      const { agents } = (await officeApi.listAgents(workspaceId)) as {
        agents: Array<{ id: string }>;
      };
      const agentId = agents[0].id;
      const agent = await officeApi.getAgent(agentId);
      expect(JSON.parse(agent.executor_preference as string)).toEqual({
        type: "remote_docker",
        executor_profile_id: remote.profileId,
      });

      await testPage.goto(`/office/agents/${agentId}/configuration?workspaceId=${workspaceId}`);
      await expect(controls.profile).toContainText("E2E build host");

      await apiClient.deleteExecutorProfile(remote.profileId);
      await testPage.reload();
      await expect(
        testPage.getByText("This Remote Docker profile is no longer available."),
      ).toBeVisible();
    } finally {
      if (workspaceId) await officeApi.deleteWorkspace(workspaceId, workspaceName);
      await remote.remove();
    }
  });

  // @covers AC-OFFICE-REMOTE-DOCKER-001.4
  test("saves a Remote Docker profile from the project dialog", async ({
    apiClient,
    testPage,
    officeSeed: _,
  }) => {
    const remote = await seedRemoteDockerProfile(apiClient, "E2E project host");
    try {
      await testPage.goto("/office/projects");
      await testPage.getByRole("button", { name: "New Project" }).first().click();
      const dialog = testPage.getByTestId("create-project-dialog");
      const controls = executorControls(testPage);
      const create = dialog.getByRole("button", { name: "Create project" });
      await dialog.getByLabel("Name").fill("Remote project");

      await controls.type.click();
      await controls.remoteDocker.click();
      await expect(create).toBeDisabled();
      await controls.profile.click();
      await testPage.getByRole("option", { name: "E2E project host" }).click();
      await create.click();
      await expect(dialog).toBeHidden();

      await testPage.getByText("Remote project").first().click();
      await expect(testPage).toHaveURL(/\/office\/projects\/[^/?]+/);
      await testPage.reload();
      await expect(controls.type).toContainText("Remote Docker");
      await expect(controls.profile).toContainText("E2E project host");
    } finally {
      await remote.remove();
    }
  });
});
