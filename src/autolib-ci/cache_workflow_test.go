package main

import (
	"strings"
	"testing"
)

func TestCICacheWorkflow(t *testing.T) {
	document := mustReadText(t, "../../.github/workflows/build-platform.yml")
	concurrency := workflowSection(t, document, "concurrency:")
	for _, text := range []string{"group: ${{ github.repository }}-autolib-release", "cancel-in-progress: false", "queue: max"} {
		if !strings.Contains(concurrency, text) {
			t.Fatalf("missing cache queue policy %s", text)
		}
	}
	plan := workflowSection(t, document, "  plan:")
	inputs := workflowSection(t, document, "      require_cached_dependencies:")
	if workflowField(t, inputs, "type") != "boolean" || workflowField(t, inputs, "default") != "false" {
		t.Fatal("strict dependency restore must be opt-in")
	}
	workspaceSelection := workflowSection(t, plan, "      - name: Plan selected work")
	if !strings.Contains(workspaceSelection, "SELECTED_WINDOWS_MODULES: ${{ inputs.windows_modules }}") ||
		!strings.Contains(workspaceSelection, `--windows-modules "$SELECTED_WINDOWS_MODULES"`) {
		t.Fatal("Windows module override does not reach the shared plan")
	}
	prepare := workflowSection(t, plan, "      - name: Prepare persistent cache")
	if !strings.Contains(prepare, "REQUIRE_CACHED_DEPENDENCIES: ${{ inputs.require_cached_dependencies }}") || !strings.Contains(prepare, `--require-cached-dependencies="$REQUIRE_CACHED_DEPENDENCIES"`) {
		t.Fatal("cache preparation does not receive the strict dependency option")
	}
	for _, text := range []string{"GITHUB_TOKEN: ${{ github.token }}", "GITEE_TOKEN: ${{ secrets.GITEE_TOKEN }}", "GITEE_REPOSITORY: ${{ vars.GITEE_REPOSITORY }}", " cache-prepare ", "--repository \"$GITHUB_REPOSITORY\"", "--plan build/ci-input/plan.json", "--run-identity build/ci-input/run.json", "--output build/ci-input/cache.json"} {
		if !strings.Contains(prepare, text) {
			t.Fatalf("missing shared cache preparation: %s", text)
		}
	}
	for _, id := range []string{"plan", "linux", "windows", "darwin"} {
		block := workflowSection(t, document, "  "+id+":")
		permissions := workflowSection(t, block, "    permissions:")
		if !strings.Contains(permissions, "contents: write") {
			t.Fatalf("cache writer %s lacks contents permission", id)
		}
		if id == "plan" {
			continue
		}
		if workflowField(t, block, "needs") != "plan" {
			t.Fatal("platform started without cache preparation", id)
		}
		toolKeys := []string{"CMAKE_COMMAND"}
		if id != "windows" {
			toolKeys = append(toolKeys, "MAKE_PROGRAM", "BUDGET")
		}
		for _, name := range []string{"Prepare platform", "Produce dependency layers", "Verify selected work"} {
			step := workflowSection(t, block, "      - name: "+name)
			anchor := strings.TrimLeft(workflowField(t, step, "env"), "&*")
			environment := workflowSection(t, block, "        env: &"+anchor)
			if !strings.Contains(step, "--cache build/ci-input/cache.json") || !strings.Contains(environment, "GITHUB_TOKEN: ${{ github.token }}") || !strings.Contains(environment, "GITEE_TOKEN: ${{ secrets.GITEE_TOKEN }}") || !strings.Contains(environment, "GITEE_REPOSITORY: ${{ vars.GITEE_REPOSITORY }}") {
				t.Fatalf("%s %s lacks explicit cache or scoped token", id, name)
			}
			for _, key := range toolKeys {
				if !strings.Contains(environment, key+": ${{ steps.environment.outputs."+strings.ToLower(key)+" }}") {
					t.Fatalf("%s %s lacks prepared %s", id, name, key)
				}
			}
		}
		environment := workflowSection(t, block, "      - name: Prepare native environment and tools")
		if strings.Contains(environment, "        env:") || strings.Contains(environment, "GITHUB_TOKEN:") || strings.Contains(environment, "GITEE_TOKEN:") {
			t.Fatal("tool bootstrap received cache credential")
		}
	}
	windows := workflowSection(t, document, "  windows:")
	download := workflowSection(t, windows, "      - name: Verify published Windows packages")
	if !strings.Contains(download, "inputs.windows_download_modules") ||
		!strings.Contains(download, "tests/autolib/run-github.cmake") ||
		!strings.Contains(download, "-DGENERATOR_TOOLSET=") {
		t.Fatal("published Windows verification must use the real download driver and toolset")
	}
	for _, forbidden := range []string{"ci-package-", "transport.tar", "continue-on-error:"} {
		if strings.Contains(document, forbidden) {
			t.Fatal("cache build contains", forbidden)
		}
	}
	publish := mustReadText(t, "../../.github/workflows/publish-artifacts.yml")
	for _, text := range []string{"workflow_run:", "queue: max", "group: ${{ github.repository }}-autolib-release"} {
		if !strings.Contains(publish, text) {
			t.Fatal("missing independent sync policy", text)
		}
	}
}
