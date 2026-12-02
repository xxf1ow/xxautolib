package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"debug/pe"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

type ciValidationOptions struct {
	Environment                        []string
	SourceRoot, InstallRoot, BuildRoot string
	CMakeCommand, MakeProgram          string
	EvidenceDirectory                  string
	Modules                            []string
	RootPackages                       []string
	Context                            ciProductionContext
}

func verifyCIEntry(source, install string) (ciEntryResult, error) {
	read := func(file string) ([]byte, error) {
		info, err := os.Lstat(file)
		if err != nil {
			return nil, fmt.Errorf("entry %s: %w", file, err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("entry must be a regular file: %s", file)
		}
		return os.ReadFile(file)
	}
	canonical, err := read(filepath.Join(source, "src", "autolib.cmake"))
	if err != nil {
		return ciEntryResult{}, err
	}
	installed, err := read(filepath.Join(install, "autolib.cmake"))
	if err != nil {
		return ciEntryResult{}, err
	}
	if !bytes.Equal(canonical, installed) {
		return ciEntryResult{}, errors.New("installed entry differs from source autolib.cmake")
	}
	return ciEntryResult{File: "autolib.cmake", SHA256: fmt.Sprintf("%x", sha256.Sum256(installed)), Verified: true}, nil
}

func ciMediaRoots(o ciValidationOptions) (opencv, gstreamer bool) {
	hasFFmpeg := slices.ContainsFunc(o.Modules, func(ref string) bool { return strings.HasPrefix(ref, "ffmpeg@") })
	opencv = hasFFmpeg && slices.ContainsFunc(o.RootPackages, func(ref string) bool { return strings.HasPrefix(ref, "opencv@") })
	gstreamer = slices.ContainsFunc(o.RootPackages, func(ref string) bool { return strings.HasPrefix(ref, "gstreamer@") })
	return opencv, gstreamer
}

func validateCIRelease(ctx context.Context, o ciValidationOptions) (string, error) {
	if err := validateCIConsumerModules(o.Modules); err != nil {
		return "", err
	}
	environment, err := loadCIEnvironment(filepath.Join(o.SourceRoot, ".github", "ci-tools.json"))
	if err != nil {
		return "", fmt.Errorf("load CI production configuration: %w", err)
	}
	if err := validateCIProductionIdentity(o.Context, environment); err != nil {
		return "", err
	}
	roots, err := validateCIValidationPaths(o)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(roots.evidence, 0755); err != nil {
		return "", fmt.Errorf("create evidence directory: %w", err)
	}
	args := []string{
		"-DSOURCE_ROOT=" + roots.source,
		"-DINSTALL_ROOT=" + roots.install,
		"-DVALIDATION_ROOT=" + roots.build,
		"-DEVIDENCE_DIRECTORY=" + roots.evidence,
		"-DGENERATOR=" + o.Context.Generator,
		"-DGENERATOR_PLATFORM=" + o.Context.Platform,
		"-DGENERATOR_TOOLSET=" + o.Context.Toolset,
		"-DCMAKE_MSVC_RUNTIME_LIBRARY=" + o.Context.Runtime,
		"-DMODULES=" + strings.Join(o.Modules, ";"),
		"-DROOT_PACKAGES=" + strings.Join(o.RootPackages, ";"),
	}
	if o.MakeProgram != "" {
		args = append(args, "-DCMAKE_MAKE_PROGRAM="+o.MakeProgram)
	}
	for _, name := range slices.Sorted(maps.Keys(o.Context.CMakeDefaults)) {
		args = append(args, "-D"+name+"="+o.Context.CMakeDefaults[name])
	}
	opencv, gstreamer := ciMediaRoots(o)
	if opencv || gstreamer {
		rtsp, rtmp, stop, err := startVideoIOFixture(ctx, o, roots.evidence, gstreamer)
		if err != nil {
			return roots.evidence, err
		}
		defer stop()
		args = append(args, "-DAUTOLIB_TEST_RTSP_URL="+rtsp)
		if gstreamer {
			args = append(args, "-DAUTOLIB_TEST_RTMP_URL="+rtmp)
		}
	}
	if gstreamer && o.Context.OS == "windows" {
		url, stop, err := startHTTPVideoFixture(roots.source)
		if err != nil {
			return roots.evidence, fmt.Errorf("start HTTP video fixture: %w", err)
		}
		defer stop()
		args = append(args, "-DAUTOLIB_TEST_HTTP_URL="+url)
	}
	driver := filepath.Join(roots.source, "tests", "autolib", "run-installed.cmake")
	validate := func(relocate bool) (string, error) {
		driverArgs := slices.Clone(args)
		if relocate {
			importer := ciImporterExecutable(o.Context.OS + "-" + o.Context.Arch)
			driverArgs = append(driverArgs, "-DRELOCATE_IMPORTER="+importer)
		}
		command := ciExternalCommand(ctx, o.CMakeCommand, append(driverArgs, "-P", driver)...)
		command.Env = ciItemEnvironment(o.Environment)
		output, err := command.CombinedOutput()
		if err != nil {
			return roots.evidence, fmt.Errorf("real consumer validation failed: %w\n%s", err, strings.TrimSpace(string(output)))
		}
		runRoot, err := validationRunFromOutput(output)
		if err != nil {
			return roots.evidence, err
		}
		install := roots.install
		if relocate {
			install = filepath.Join(runRoot, "install")
		}
		packageRoots := make([]string, 0, len(o.Modules))
		for _, module := range o.Modules {
			parts := strings.SplitN(module, "@", 2)
			packageRoots = append(packageRoots, filepath.Join(install, parts[0], parts[1]))
		}
		switch o.Context.OS {
		case "windows":
			err = verifyWindowsPackageInputs(runRoot, packageRoots)
		case "darwin":
			err = verifyDarwinPackageInputs(runRoot, packageRoots, environment.Production.Darwin.DeploymentTarget)
		default:
			err = verifyLinuxABIEvidence(runRoot, packageRoots, environment.Production.Linux.GlibcMax)
		}
		return runRoot, err
	}
	runRoot, err := validate(false)
	if err != nil || !(opencv || gstreamer) {
		return runRoot, err
	}
	return validate(true)
}

func validateCIConsumerModules(modules []string) error {
	if len(modules) == 0 {
		return errors.New("CI consumer modules are required")
	}
	seen := map[string]bool{}
	for _, name := range modules {
		parts := strings.Split(name, "@")
		valid := len(parts) == 2 && ciModuleName.MatchString(parts[0]) && ciModuleName.MatchString(parts[1])
		if !valid || seen[name] {
			return fmt.Errorf("invalid CI consumer module %q", name)
		}
		seen[name] = true
	}
	return nil
}

var ciModuleName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.+\-]*$`)

func validateCIProductionIdentity(c ciProductionContext, environment ciEnvironmentConfig) error {
	common := environment.Production.Common
	if c.Configuration != common.Configuration {
		return fmt.Errorf("CI consumer configuration %q does not match production configuration %q", c.Configuration, common.Configuration)
	}
	expected := common.CMakeDefaults
	if c.OS == "darwin" || c.OS == "windows" {
		native, err := ciProductionForPlatform(c.OS+"-"+c.Arch, environment)
		if err != nil {
			return err
		}
		expected = native.CMakeDefaults
	}
	if !equalStringMap(c.CMakeDefaults, expected) {
		return errors.New("CI consumer CMake defaults do not match the production configuration")
	}
	switch c.OS {
	case "windows":
		windows := environment.Production.Windows
		if c.Arch != "x86_64" || c.Generator != windows.Generator || c.Platform != windows.Platform || c.Toolset != windows.Toolset || c.Runtime != windows.Runtime || !c.MultiConfig {
			return errors.New("Windows CI consumer identity does not match the production configuration")
		}
		if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
			return fmt.Errorf("Windows CI consumer must run natively on windows-x86_64, got %s-%s", runtime.GOOS, runtime.GOARCH)
		}
	case "darwin":
		if c.Arch != "aarch64" || c.Generator != environment.Production.Darwin.Generator || c.Platform != "" || c.Toolset != "" || c.Runtime != "" || c.MultiConfig {
			return errors.New("Darwin CI consumer requires native ARM64 Unix Makefiles")
		}
	case "linux":
		linux := environment.Production.Linux
		if c.Generator != linux.Generator || c.Platform != "" || c.Toolset != "" || c.Runtime != "" || c.MultiConfig {
			return errors.New("Linux CI consumer requires single-config Unix Makefiles without a Windows runtime")
		}
		if runtime.GOOS != "linux" {
			return fmt.Errorf("Linux ABI validation must run on Linux, got %s", runtime.GOOS)
		}
		wantArch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
		if c.Arch != wantArch {
			return fmt.Errorf("Linux ABI validation must run natively on %s, got %s", c.Arch, wantArch)
		}
	default:
		return fmt.Errorf("unsupported CI consumer OS %q", c.OS)
	}
	return nil
}

type ciValidationRoots struct{ source, install, build, evidence string }

func validateCIValidationPaths(o ciValidationOptions) (ciValidationRoots, error) {
	paths := []struct {
		name, value string
	}{
		{"source root", o.SourceRoot}, {"install root", o.InstallRoot}, {"validation root", o.BuildRoot},
		{"CMake command", o.CMakeCommand}, {"evidence directory", o.EvidenceDirectory},
	}
	for _, item := range paths {
		if strings.TrimSpace(item.value) == "" {
			return ciValidationRoots{}, fmt.Errorf("%s cannot be empty", item.name)
		}
	}
	source, err := filepath.Abs(o.SourceRoot)
	if err != nil {
		return ciValidationRoots{}, err
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil {
		return ciValidationRoots{}, fmt.Errorf("resolve source root: %w", err)
	}
	resolved := make([]string, len(paths)-1)
	for i, item := range paths[1:] {
		absolute, err := filepath.Abs(item.value)
		if err != nil {
			return ciValidationRoots{}, err
		}
		if item.name != "CMake command" {
			absolute, err = resolveExistingPrefix(absolute)
			if err != nil {
				return ciValidationRoots{}, fmt.Errorf("resolve %s: %w", item.name, err)
			}
		}
		resolved[i] = absolute
		if item.name != "CMake command" {
			if err := requirePathWithin(source, absolute, item.name); err != nil {
				return ciValidationRoots{}, err
			}
		}
	}
	return ciValidationRoots{source: source, install: resolved[0], build: resolved[1], evidence: resolved[3]}, nil
}

func resolveExistingPrefix(path string) (string, error) {
	current := path
	var suffix []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return filepath.Clean(resolved), nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		suffix = append(suffix, filepath.Base(current))
		current = parent
	}
}

func requirePathWithin(root, path, label string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return fmt.Errorf("%s must resolve inside source root", label)
	}
	return nil
}

func validationRunFromOutput(output []byte) (string, error) {
	for _, line := range strings.Split(string(output), "\n") {
		const prefix = "-- Installed consumer validation: "
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), prefix)), nil
		}
	}
	return "", errors.New("validation driver did not report its evidence directory")
}

func verifyImporterNoCRuntime(path string) error {
	if runtime.GOOS == "darwin" {
		return validateDarwinBinary(path, "15.0", true)
	}
	if runtime.GOOS == "windows" {
		file, err := pe.Open(path)
		if err != nil {
			return fmt.Errorf("inspect importer PE imports: %w", err)
		}
		defer file.Close()
		if file.FileHeader.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
			return fmt.Errorf("importer architecture is not x86_64")
		}
		libraries, err := file.ImportedLibraries()
		if err != nil {
			return fmt.Errorf("inspect importer PE imports: %w", err)
		}
		for _, library := range libraries {
			name := strings.ToLower(library)
			if strings.Contains(name, "msvcp") || strings.Contains(name, "vcruntime") || strings.Contains(name, "ucrt") || strings.Contains(name, "libstdc++") || strings.Contains(name, "libgcc") {
				return fmt.Errorf("pure-Go importer depends on C/C++ runtime %s", library)
			}
		}
		return nil
	}
	file, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("inspect importer ELF dependencies: %w", err)
	}
	defer file.Close()
	want := elf.EM_X86_64
	if runtime.GOARCH == "arm64" {
		want = elf.EM_AARCH64
	}
	if file.Machine != want {
		return fmt.Errorf("importer ELF architecture %v does not match host %s", file.Machine, runtime.GOARCH)
	}
	libraries, err := file.ImportedLibraries()
	if err != nil {
		return fmt.Errorf("inspect importer ELF dependencies: %w", err)
	}
	if len(libraries) != 0 {
		return fmt.Errorf("pure-Go importer has dynamic C/C++ runtime dependencies: %v", libraries)
	}
	return nil
}

func requireCIPathInPackages(packageRoots []string, path, label string) error {
	for _, root := range packageRoots {
		if err := requirePathWithin(root, filepath.Clean(path), label); err == nil {
			return nil
		}
	}
	return fmt.Errorf("%s must resolve inside selected installed packages: %s", label, path)
}

func verifyWindowsPackageInputs(root string, packageRoots []string) error {
	linkData, err := os.ReadFile(filepath.Join(root, "build", "link-inputs-Release.txt"))
	if err != nil {
		return fmt.Errorf("read Windows consumer package link inputs: %w", err)
	}
	linkText := string(linkData)
	for _, input := range strings.Split(strings.TrimSpace(linkText), "\n") {
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if err := requireCIPathInPackages(packageRoots, input, "Windows consumer link input"); err != nil {
			return err
		}
	}
	if !strings.Contains(strings.ToLower(linkText), "flann") {
		return nil
	}
	properties, err := os.ReadFile(filepath.Join(root, "build", "imported-properties.txt"))
	if err != nil {
		return fmt.Errorf("read Windows consumer imported properties: %w", err)
	}
	flannDirectLZ4 := false
	for _, line := range strings.Split(string(properties), "\n") {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 || !strings.EqualFold(fields[0], "flann::flann") || !strings.EqualFold(fields[1], "INTERFACE_LINK_LIBRARIES") {
			continue
		}
		for _, link := range strings.Split(fields[2], ";") {
			if !strings.Contains(strings.ToLower(link), "lz4") {
				continue
			}
			if err := requireCIPathInPackages(packageRoots, link, "FLANN direct LZ4 link input"); err != nil {
				return err
			}
			flannDirectLZ4 = true
		}
	}
	if !flannDirectLZ4 {
		return errors.New("Windows consumer does not record FLANN's direct lz4 link input from the prepared package")
	}
	return nil
}

func verifyLinuxABIEvidence(root string, packageRoots []string, glibcMax string) error {
	required, err := collectLinuxABIVersions(root, packageRoots)
	if err != nil {
		return err
	}
	if err := verifyLinuxABIVersions(required, glibcMax); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, "abi-requirements.txt"), []byte(strings.Join(required, "\n")+"\n"), 0644); err != nil {
		return fmt.Errorf("write consumer ABI requirements: %w", err)
	}
	return nil
}

var abiVersionPattern = regexp.MustCompile(`(?:^|\s)\(?(GLIBC_[0-9.]+|GLIBCXX_[0-9.]+|CXXABI_[0-9.]+|GCC_[0-9.]+)\)?(?:\s|$)`)

func collectLinuxABIVersions(root string, packageRoots []string) ([]string, error) {
	consumerFiles := []string{filepath.Join(root, "build", "autolib_smoke")}
	for _, packageRoot := range packageRoots {
		err := filepath.WalkDir(packageRoot, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() && strings.Contains(entry.Name(), ".so") {
				consumerFiles = append(consumerFiles, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	required := map[string]bool{}
	for _, file := range consumerFiles {
		undefined, err := linuxObjdumpRequirements(file)
		if err != nil {
			return nil, fmt.Errorf("inspect consumer ABI symbols in %s: %w", file, err)
		}
		maps.Copy(required, undefined)
	}
	return slices.Sorted(maps.Keys(required)), nil
}

func linuxObjdumpRequirements(path string) (map[string]bool, error) {
	output, err := ciExternalCommand(context.Background(), "objdump", "-T", path).CombinedOutput()
	if err != nil {
		return nil, err
	}
	undefined := map[string]bool{}
	for _, line := range strings.Split(string(output), "\n") {
		for _, match := range abiVersionPattern.FindAllStringSubmatch(line, -1) {
			if strings.Contains(line, "*UND*") {
				undefined[match[1]] = true
			}
		}
	}
	return undefined, nil
}

func verifyLinuxABIVersions(required []string, glibcMax string) error {
	limit := "GLIBC_" + glibcMax
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+$`).MatchString(glibcMax) {
		return fmt.Errorf("invalid configured glibc maximum %q", glibcMax)
	}
	for _, version := range required {
		if strings.HasPrefix(version, "GLIBC_") && compareVersion(version, limit) > 0 {
			return fmt.Errorf("consumer requires %s, above the configured %s release limit", version, limit)
		}
	}
	return nil
}

func compareVersion(left, right string) int {
	l := strings.TrimPrefix(left, "GLIBC_")
	r := strings.TrimPrefix(right, "GLIBC_")
	var a, b int
	if _, err := fmt.Sscanf(l, "%d.%d", &a, new(int)); err != nil {
		return 1
	}
	var aMinor, bMinor int
	_, _ = fmt.Sscanf(l, "%d.%d", &a, &aMinor)
	_, _ = fmt.Sscanf(r, "%d.%d", &b, &bMinor)
	if a != b {
		return a - b
	}
	return aMinor - bMinor
}
