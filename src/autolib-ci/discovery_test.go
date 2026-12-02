package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func discoveryBuilder(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "builder"+executableSuffix())
	cmd := exec.Command("cmake", "-P", filepath.Join(root, "src/autolib-builder/go-sdk.cmake"), "--", "build", "-o", output, "./src/autolib-builder")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fixture builder: %v\n%s", err, out)
	}
	return output
}

func discoveryRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, file := range []string{"go.mod", "go.sum", "CMakeLists.txt", "src/autolib-builder/fixture.go"} {
		writeCIFixture(t, root, file, "")
	}
	return root
}

func discoveryModule(t *testing.T, root, name string, adapter bool, depends string) {
	t.Helper()
	discoveryVersion(t, root, name, "1.0", adapter, depends)
}

func discoveryVersion(t *testing.T, root, name, version string, adapter bool, depends string) {
	t.Helper()
	if !strings.Contains(depends, "package_platforms") {
		depends = "package_platforms=['windows-x86_64','linux-x86_64','linux-aarch64','darwin-aarch64']\n" + depends
	}
	declaration := "type='cmake'\n" + depends + "\n[source]\nGIT_REPOSITORY='fixture'\nGIT_TAG='0123456789012345678901234567890123456789'\n"
	writeCIFixture(t, root, "src/dependencies/"+name+"/package.toml", "latest='"+version+"'\n")
	writeCIFixture(t, root, "src/dependencies/"+name+"/"+version+"/module.toml", declaration)
	if adapter {
		writeCIFixture(t, root, "src/dependencies/"+name+"/"+version+"/autolib-import.cmake", "message(FATAL_ERROR \"planning must not execute adapters\")\n")
	}
}

func TestCIPlanWindowsModuleOverride(t *testing.T) {
	builder, root := discoveryBuilder(t), discoveryRoot(t)
	discoveryModule(t, root, "media", true, "")
	discoveryModule(t, root, "other", true, "")
	output := filepath.Join(root, "plan.json")
	var stdout, stderr bytes.Buffer
	args := []string{"plan", "--source-root", root, "--builder-file", builder, "--output", output,
		"--platforms", "all", "--modules", "media", "--windows-modules", "all"}
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("plan command failed: %s", stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var plan ciPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Platforms) != 4 {
		t.Fatalf("expected four platforms: %+v", plan.Platforms)
	}
	for _, platform := range plan.Platforms {
		want := []string{"media@1.0"}
		if platform.ID == "windows-x86_64" {
			want = append(want, "other@1.0")
		}
		if !reflect.DeepEqual(platform.Roots, want) {
			t.Errorf("%s roots = %v, want %v", platform.ID, platform.Roots, want)
		}
	}
}

func TestCIDiscoveryFiltering(t *testing.T) {
	builder := discoveryBuilder(t)
	t.Run("workflow default prepares tools only", func(t *testing.T) {
		data, err := os.ReadFile("../../.github/workflows/build-platform.yml")
		if err != nil {
			t.Fatal(err)
		}
		document := strings.ReplaceAll(string(data), "\r\n", "\n")
		input := workflowSection(t, document, "      modules:")
		selection := strings.Trim(workflowField(t, input, "default"), "'\"")
		root := discoveryRoot(t)
		discoveryModule(t, root, "fresh", true, "")
		discoveryModule(t, root, "independent", true, "")
		discoveryModule(t, root, "local", false, "")
		plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Platforms: stringPointer("linux-x86_64"), Modules: &selection})
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.RequestedModules) != 0 || len(plan.Platforms) != 1 || len(plan.Platforms[0].Layers) != 0 {
			t.Fatalf("workflow default did not plan tools only: %+v", plan)
		}
	})
	for _, kind := range []string{"missing dependencies directory", "source path is file", "unreadable dependencies directory", "unreadable module directory"} {
		t.Run(kind, func(t *testing.T) {
			root := discoveryRoot(t)
			switch kind {
			case "source path is file":
				root = filepath.Join(t.TempDir(), "source")
				if err := os.WriteFile(root, nil, 0644); err != nil {
					t.Fatal(err)
				}
			case "unreadable dependencies directory", "unreadable module directory":
				discoveryModule(t, root, "fresh", true, "")
				directory := filepath.Join(root, "src/dependencies")
				if kind == "unreadable module directory" {
					directory = filepath.Join(directory, "fresh")
				}
				if err := os.Chmod(directory, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.Chmod(directory, 0755) })
				if _, err := os.ReadDir(directory); err == nil {
					t.Skip("host permissions do not make mode 000 directory unreadable")
				}
			}
			plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Modules: stringPointer("all")})
			if kind == "unreadable module directory" {
				if err != nil || len(plan.Platforms[0].FailedRoots) != 1 || plan.Platforms[0].FailedRoots[0].Root != "fresh" {
					t.Fatalf("bounded directory error not reported: %+v %v", plan, err)
				}
			} else if err == nil {
				t.Fatal("unreadable discovery source accepted as no work")
			}
		})
	}
	t.Run("empty dependencies directory retains tool work", func(t *testing.T) {
		root := discoveryRoot(t)
		if err := os.MkdirAll(filepath.Join(root, "src/dependencies"), 0755); err != nil {
			t.Fatal(err)
		}
		plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Modules: stringPointer("all")})
		if err != nil || len(plan.Platforms) != 4 || len(plan.RequestedModules) != 0 {
			t.Fatalf("empty module directory: %+v %v", plan, err)
		}
	})
	t.Run("publisher follows effective universal module", func(t *testing.T) {
		root := discoveryRoot(t)
		discoveryModule(t, root, "universal", true, "")
		file := filepath.Join(root, "src/dependencies/universal/1.0/module.toml")
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(strings.Replace(string(data), "package_platforms=['windows-x86_64','linux-x86_64','linux-aarch64','darwin-aarch64']", "package_platforms=['any-any']", 1)), 0644); err != nil {
			t.Fatal(err)
		}
		plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Modules: stringPointer("all")})
		if err != nil || plan.Publishers["universal@1.0"] != "linux-x86_64" {
			t.Fatalf("publisher depends on package name: %+v %v", plan, err)
		}
	})
	t.Run("no eligible roots retain tool work", func(t *testing.T) {
		root := discoveryRoot(t)
		discoveryModule(t, root, "local", false, "")
		plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Modules: stringPointer("all")})
		if err != nil || len(plan.Platforms) != 4 || len(plan.RequestedModules) != 0 {
			t.Fatalf("ineligible discovery retained work: %+v %v", plan, err)
		}
	})
	for _, selection := range []string{"all", "fresh,local,blocked,independent", "local", "blocked"} {
		t.Run("selection="+selection, func(t *testing.T) {
			root := discoveryRoot(t)
			discoveryModule(t, root, "shared", true, "")
			discoveryModule(t, root, "fresh", true, "depends=['shared@1.0']\n")
			discoveryModule(t, root, "independent", true, "depends=['shared@1.0']\n")
			discoveryModule(t, root, "local", false, "")
			discoveryModule(t, root, "middle", true, "depends=['local@1.0','orphan@1.0']\n")
			discoveryModule(t, root, "orphan", true, "")
			discoveryModule(t, root, "blocked", true, "depends=['middle@1.0']\n")
			plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Platforms: stringPointer("linux-x86_64"), Modules: &selection})
			if err != nil {
				t.Fatal(err)
			}
			if selection == "local" || selection == "blocked" {
				if len(plan.Platforms) != 1 || len(plan.Platforms[0].Layers) != 0 || len(plan.Publishers) != 0 {
					t.Fatalf("filtered work retained: %+v", plan)
				}
				return
			}
			want := [][]string{{"shared@1.0"}, {"fresh@1.0", "independent@1.0"}}
			if selection == "all" {
				want = [][]string{{"orphan@1.0", "shared@1.0"}, {"fresh@1.0", "independent@1.0"}}
			}
			if len(plan.Platforms) != 1 || !reflect.DeepEqual(plan.Platforms[0].Layers, want) {
				t.Fatalf("effective closure: %+v", plan)
			}
		})
	}
	for _, kind := range []string{"unknown", "empty item", "broken declaration", "broken local declaration", "directory adapter", "unreadable adapter"} {
		t.Run(kind, func(t *testing.T) {
			root := discoveryRoot(t)
			discoveryModule(t, root, "fresh", true, "")
			selection := "fresh"
			switch kind {
			case "unknown":
				selection = "missing"
			case "empty item":
				selection = "fresh,"
			case "broken declaration":
				writeCIFixture(t, root, "src/dependencies/fresh/1.0/module.toml", "broken=[")
			case "broken local declaration":
				if err := os.Remove(filepath.Join(root, "src/dependencies/fresh/1.0/autolib-import.cmake")); err != nil {
					t.Fatal(err)
				}
				writeCIFixture(t, root, "src/dependencies/fresh/1.0/module.toml", "broken=[")
			case "unreadable adapter":
				file := filepath.Join(root, "src/dependencies/fresh/1.0/autolib-import.cmake")
				if err := os.Chmod(file, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.Chmod(file, 0644) })
				if f, err := os.Open(file); err == nil {
					f.Close()
					t.Skip("host permissions do not make mode 000 unreadable")
				}
			case "directory adapter":
				file := filepath.Join(root, "src/dependencies/fresh/1.0/autolib-import.cmake")
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(file, 0755); err != nil {
					t.Fatal(err)
				}
			}
			plan, err := planCI(context.Background(), ciPlanOptions{SourceRoot: root, BuilderFile: builder, Modules: &selection})
			if kind == "unknown" || kind == "broken declaration" || kind == "broken local declaration" {
				if err != nil || len(plan.Platforms[0].FailedRoots) != 1 || len(plan.Platforms[0].Roots) != 0 || len(plan.Platforms[0].FilteredRoots) != 0 {
					t.Fatalf("recipe failure not retained: %+v %v", plan, err)
				}
			} else if err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}

func TestCIDescriptionContract(t *testing.T) {
	builder := discoveryBuilder(t)
	root := discoveryRoot(t)
	discoveryModule(t, root, "demo", true, "")
	data, err := exec.Command(builder, "describe", "--source-root="+root, "--system-name=Linux", "--architecture=x86_64", "--module=demo").CombinedOutput()
	if err != nil {
		t.Fatalf("describe: %v %s", err, data)
	}
	if strings.Contains(string(data), `"configuration"`) {
		t.Fatal("builder still emits configuration")
	}
	var description moduleDescription
	if err := json.Unmarshal(data, &description); err != nil {
		t.Fatal(err)
	}
	if err := validateModuleDescription(description, "Linux", "x86_64", []string{"demo"}); err != nil {
		t.Fatal(err)
	}
}
