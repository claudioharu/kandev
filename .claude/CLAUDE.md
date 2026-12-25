# graphify
- **graphify** (`.claude/skills/graphify/SKILL.md`) - any input to knowledge graph. Trigger: `/graphify`
When the user types `/graphify`, use the installed graphify skill or instructions before doing anything else.

# Context7 Skill

## Purpose

Use Context7 to retrieve up-to-date, version-specific documentation for libraries, frameworks, SDKs, APIs and development tools.

The goal is to ensure that implementations are based on official and current documentation rather than outdated model knowledge.

## When to Use

Use Context7 whenever:

- Implementing features involving external libraries or frameworks.
- Creating or modifying integrations with third-party APIs.
- Looking up library methods, classes, properties or configuration options.
- Configuring build tools, package managers or development environments.
- Troubleshooting framework-specific behavior.
- Updating dependencies or migrating between library versions.
- Generating code that depends on a specific framework or library version.
- The user explicitly requests documentation research.

## Workflow

### 1. Identify the Technology

Determine which library, framework or tool is relevant to the task.

Identify the version being used whenever possible.

Prioritize versions declared in:

- `package.json`
- `pom.xml`
- `build.gradle` / `build.gradle.kts`
- `requirements.txt`
- `pyproject.toml`
- `go.mod`
- Lock files
- Project configuration files

Do not assume the latest version is the version used by the project.

### 2. Resolve the Library

Use the Context7 MCP tools to resolve the library identifier.

- Search for the exact library.
- Prefer official documentation.
- Prefer the documentation matching the project's installed version.
- Avoid selecting similarly named libraries or unrelated packages.

### 3. Retrieve Documentation

Use Context7 to retrieve documentation relevant to the implementation.

Focus on:

- Official API references.
- Installation instructions.
- Configuration options.
- Code examples.
- Best practices.
- Breaking changes.
- Version-specific limitations.

Retrieve only the documentation relevant to the current task.

### 4. Implement Based on Documentation

Before implementing:

- Verify that the proposed APIs actually exist.
- Verify method signatures and parameter types.
- Verify configuration properties.
- Check compatibility with the project's dependency versions.
- Follow documented usage patterns.

Do not invent methods, parameters, annotations, configuration properties or APIs.

If documentation does not provide sufficient information, explicitly identify the uncertainty instead of guessing.

### 5. Validate the Implementation

After implementation:

- Check compatibility with the installed library version.
- Run relevant tests.
- Run compilation or type checking when applicable.
- Review deprecated APIs and migration requirements.
- Correct discrepancies between the implementation and official documentation.

## Priority Rules

When sources conflict, use this priority:

1. Official documentation for the installed version.
2. Official API reference for the installed version.
3. Official migration guides and release notes.
4. Official examples and repositories.
5. General technical knowledge.

Never prefer an example from an outdated version over the official documentation for the version installed in the project.

## Important Rules

- Context7 is the preferred source for external library documentation.
- Do not query Context7 unnecessarily for basic language syntax or general programming concepts.
- Do not assume that documentation for the latest release applies to the current project.
- Do not blindly copy examples without checking compatibility.
- Do not introduce dependency upgrades just to make an example work.
- Preserve the project's existing architectural and coding conventions.
- If Context7 cannot resolve a library or retrieve relevant documentation, report that limitation and use another reliable source.
- Never claim that documentation was consulted if the Context7 tools were not actually used.

## Expected Behavior

When implementing a task involving a third-party technology:

1. Identify the relevant library and version.
2. Consult Context7 when applicable.
3. Base implementation decisions on retrieved documentation.
4. Implement using compatible APIs.
5. Validate the result.
6. Report relevant documentation limitations or compatibility concerns.