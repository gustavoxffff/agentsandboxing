package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gustavoxffff/agentsandboxing/internal/config"
)

func testLayout(t *testing.T) Layout {
	t.Helper()
	home := t.TempDir()
	root := filepath.Join(home, ".local", "state", "asb", "sandboxes", "proj-12345678")
	opencode := filepath.Join(root, "opencode")
	return Layout{
		ID:               "proj-12345678",
		Home:             home,
		HostRoot:         root,
		HostOpencodeRoot: opencode,
		HostEnvFile:      filepath.Join(root, ".asb-env"),
		HostGitConfig:    filepath.Join(root, ".gitconfig"),
		ProxyDir:         filepath.Join(home, "runtime"),
		ProxySocket:      filepath.Join(home, "runtime", "proxy.sock"),
		InsideRoot:       root,
		InsideConfigHome: filepath.Join(opencode, "config"),
		InsideDataHome:   filepath.Join(opencode, "data"),
		InsideStateHome:  filepath.Join(opencode, "state"),
		InsideCacheHome:  filepath.Join(opencode, "cache"),
		InsideRuntimeDir: "/run/asb/runtime",
		InsideProxyDir:   "/run/asb/proxy",
		InsideProxySock:  "/run/asb/proxy/proxy.sock",
		InsideBinary:     "/run/asb/bin/asb",
		InsideEnvFile:    filepath.Join(root, ".asb-env"),
		InsideGitConfig:  filepath.Join(home, ".gitconfig"),
	}
}

func build(t *testing.T, profile config.Profile, command ...string) (Layout, []string) {
	return buildWithGit(t, profile, config.GitModeOff, nil, command...)
}

func buildWithGit(t *testing.T, profile config.Profile, mode config.GitMode, keys []string, command ...string) (Layout, []string) {
	t.Helper()
	layout := testLayout(t)
	if command == nil {
		command = []string{"true"}
	}
	args, err := BuildArgs(Options{
		ProjectDir: t.TempDir(),
		Profile:    profile,
		Layout:     layout,
		Env: []string{
			"HOME=" + layout.Home,
			"TMPDIR=/tmp",
			"XDG_CONFIG_HOME=" + layout.InsideConfigHome,
		},
		EnvFile:    layout.InsideEnvFile,
		Command:    command,
		SelfPath:   "/usr/bin/asb",
		ResolvDest: "/etc/resolv.conf",
		GitMode:    mode,
		GitKeys:    keys,
	})
	if err != nil {
		t.Fatal(err)
	}
	return layout, args
}

func contains(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

func containsPair(args []string, flag, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}

func containsSetenv(args []string, name, value string) bool {
	for i := 0; i+2 < len(args); i++ {
		if args[i] == "--setenv" && args[i+1] == name && args[i+2] == value {
			return true
		}
	}
	return false
}

func TestBuildArgsNone(t *testing.T) {
	layout, args := build(t, config.ProfileNone)
	for _, want := range []string{"--unshare-net", "--clearenv", "--unshare-pid", "--die-with-parent", "--new-session"} {
		if !contains(args, want) {
			t.Fatalf("missing %s in %v", want, args)
		}
	}
	if !containsSetenv(args, "XDG_CONFIG_HOME", layout.InsideConfigHome) {
		t.Fatalf("XDG_CONFIG_HOME does not point to the sandbox: %v", args)
	}
	if contains(args, "bridge") {
		t.Fatalf("profile none should not use bridge: %v", args)
	}
}

func TestBuildArgsHost(t *testing.T) {
	_, args := build(t, config.ProfileHost)
	if contains(args, "--unshare-net") {
		t.Fatalf("profile host should not isolate the network: %v", args)
	}
	if !contains(args, "--clearenv") {
		t.Fatalf("profile host should clear the environment: %v", args)
	}
}

func TestBuildArgsAllowlist(t *testing.T) {
	layout, args := build(t, config.ProfileAllowlist)
	for _, want := range []string{"--unshare-net", "bridge", "--socket", "/run/asb/proxy/proxy.sock"} {
		if !contains(args, want) {
			t.Fatalf("missing %s in %v", want, args)
		}
	}
	if !containsPair(args, "--ro-bind", "/usr/bin/asb") {
		t.Fatalf("asb binary not mounted read-only: %v", args)
	}
	if !containsPair(args, "--ro-bind", layout.ProxyDir) {
		t.Fatalf("proxy directory not mounted read-only: %v", args)
	}
}

func TestBuildArgsUsesExecWrapper(t *testing.T) {
	for _, profile := range []config.Profile{config.ProfileHost, config.ProfileNone, config.ProfileAllowlist} {
		layout, args := build(t, profile)
		if !contains(args, "exec") {
			t.Fatalf("%s: missing asb exec wrapper: %v", profile, args)
		}
		if !containsPair(args, "--env-file", layout.InsideEnvFile) {
			t.Fatalf("%s: missing --env-file %s: %v", profile, layout.InsideEnvFile, args)
		}
		if !containsPair(args, "--ro-bind", "/usr/bin/asb") {
			t.Fatalf("%s: asb binary not mounted read-only: %v", profile, args)
		}
	}
}

func TestBuildArgsRejectsNonToolSetenv(t *testing.T) {
	layout := testLayout(t)
	_, err := BuildArgs(Options{
		ProjectDir: t.TempDir(),
		Profile:    config.ProfileNone,
		Layout:     layout,
		Env:        []string{"GITHUB_TOKEN=ghp_secret_value"},
		EnvFile:    layout.InsideEnvFile,
		Command:    []string{"true"},
		SelfPath:   "/usr/bin/asb",
	})
	if err == nil {
		t.Fatal("BuildArgs accepted a non-tool --setenv variable")
	}
	if strings.Contains(err.Error(), "ghp_secret_value") {
		t.Fatalf("error leaked the value: %v", err)
	}
}

func TestBuildArgsNeverMountsGlobalOpencodeState(t *testing.T) {
	_, args := build(t, config.ProfileHost)
	home, _ := os.UserHomeDir()
	forbidden := []string{
		filepath.Join(home, ".config", "opencode"),
		filepath.Join(home, ".local", "share", "opencode"),
		filepath.Join(home, ".local", "state", "opencode"),
		filepath.Join(home, ".cache", "opencode"),
		filepath.Join(home, ".local", "share", "opencode", "opencode.db"),
	}
	joined := strings.Join(args, "\n")
	for _, path := range forbidden {
		if strings.Contains(joined, path) {
			t.Fatalf("global state mounted: %s\n%s", path, joined)
		}
	}
}

func TestBuildArgsGitConfigOff(t *testing.T) {
	_, args := buildWithGit(t, config.ProfileHost, config.GitModeOff, nil)
	joined := strings.Join(args, "\n")
	if strings.Contains(joined, ".gitconfig") {
		t.Fatalf("git mode off should not mount .gitconfig:\n%s", joined)
	}
}

func TestBuildArgsGitConfigMinimal(t *testing.T) {
	layout := testLayout(t)
	// The generated .gitconfig must exist for it to be bind-mounted.
	if err := os.MkdirAll(filepath.Dir(layout.HostGitConfig), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.HostGitConfig, []byte("[user]\n\tname = Git User\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args, err := BuildArgs(Options{
		ProjectDir: t.TempDir(),
		Profile:    config.ProfileHost,
		Layout:     layout,
		Env: []string{
			"HOME=" + layout.Home,
			"TMPDIR=/tmp",
			"XDG_CONFIG_HOME=" + layout.InsideConfigHome,
		},
		EnvFile:    layout.InsideEnvFile,
		Command:    []string{"true"},
		SelfPath:   "/usr/bin/asb",
		ResolvDest: "/etc/resolv.conf",
		GitMode:    config.GitModeMinimal,
		GitKeys:    nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(args, layout.HostGitConfig) {
		t.Fatalf("git mode minimal should bind-mount generated .gitconfig:\n%v", args)
	}
	if !contains(args, layout.InsideGitConfig) {
		t.Fatalf("git mode minimal should mount at $HOME/.gitconfig:\n%v", args)
	}
	// --ro-bind must immediately precede the source path.
	found := false
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--ro-bind" && args[i+1] == layout.HostGitConfig {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("--ro-bind should precede %s:\n%v", layout.HostGitConfig, args)
	}
}

func TestBuildArgsGitConfigMinimalMissingFile(t *testing.T) {
	// When the generated .gitconfig does not exist (e.g. host has no .gitconfig
	// or no keys matched), nothing is bind-mounted.
	layout := testLayout(t)
	args, err := BuildArgs(Options{
		ProjectDir: t.TempDir(),
		Profile:    config.ProfileHost,
		Layout:     layout,
		Env: []string{
			"HOME=" + layout.Home,
			"TMPDIR=/tmp",
			"XDG_CONFIG_HOME=" + layout.InsideConfigHome,
		},
		EnvFile:    layout.InsideEnvFile,
		Command:    []string{"true"},
		SelfPath:   "/usr/bin/asb",
		ResolvDest: "/etc/resolv.conf",
		GitMode:    config.GitModeMinimal,
		GitKeys:    nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if contains(args, layout.HostGitConfig) {
		t.Fatalf("missing .gitconfig should not be bind-mounted:\n%v", args)
	}
}

func TestBuildArgsGitConfigManual(t *testing.T) {
	_, args := buildWithGit(t, config.ProfileHost, config.GitModeManual, []string{"user.name"})
	joined := strings.Join(args, "\n")
	if !strings.Contains(joined, "--ro-bind") && !strings.Contains(joined, ".gitconfig") {
		t.Fatalf("git mode manual should bind-mount generated .gitconfig:\n%s", joined)
	}
}

func TestBuildArgsRejectsGitKeysWithoutManual(t *testing.T) {
	layout := testLayout(t)
	_, err := BuildArgs(Options{
		ProjectDir: t.TempDir(),
		Profile:    config.ProfileHost,
		Layout:     layout,
		Env:        []string{"HOME=" + layout.Home},
		EnvFile:    layout.InsideEnvFile,
		Command:    []string{"true"},
		SelfPath:   "/usr/bin/asb",
		ResolvDest: "/etc/resolv.conf",
		GitMode:    config.GitModeMinimal,
		GitKeys:    []string{"user.name"},
	})
	if err == nil {
		t.Fatal("git.keys with non-manual mode should be rejected")
	}
}

func TestDefaultID(t *testing.T) {
	a := DefaultID("/tmp/proj")
	b := DefaultID("/tmp/proj")
	if a != b {
		t.Fatalf("non-deterministic id: %s != %s", a, b)
	}
	if !strings.HasPrefix(a, "proj-") || len(a) != len("proj-")+8 {
		t.Fatalf("unexpected id: %s", a)
	}
	if got := DefaultID("/tmp/my project!"); !strings.HasPrefix(got, "my-project-") {
		t.Fatalf("unexpected sanitization: %s", got)
	}
}

func TestNewLayoutUsesXDGStateHome(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	project := t.TempDir()
	layout, err := NewLayout(project, "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(state, "asb", "sandboxes", layout.ID)
	if layout.HostRoot != want {
		t.Fatalf("HostRoot = %s, expected %s", layout.HostRoot, want)
	}
	if !strings.HasPrefix(layout.InsideRoot, layout.Home) {
		t.Fatalf("InsideRoot outside HOME: %s", layout.InsideRoot)
	}
	if len(layout.ProxySocket) > 100 {
		t.Fatalf("socket too long: %s", layout.ProxySocket)
	}
}

func TestCreateDirs(t *testing.T) {
	layout := testLayout(t)
	if err := layout.CreateDirs(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(layout.ProxyDir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("proxy directory permission = %04o", info.Mode().Perm())
	}
	for _, dir := range []string{"config", "data", "state", "cache"} {
		if info, err := os.Stat(filepath.Join(layout.HostOpencodeRoot, dir)); err != nil || !info.IsDir() {
			t.Fatalf("directory %s not created: %v", dir, err)
		}
	}
}

func TestResolvContent(t *testing.T) {
	if got := ResolvContent(config.ProfileNone); !strings.Contains(got, "nameserver 127.0.0.1") {
		t.Fatalf("none: %q", got)
	}
	if got := ResolvContent(config.ProfileAllowlist); !strings.Contains(got, "nameserver 127.0.0.1") {
		t.Fatalf("allowlist: %q", got)
	}
	if got := ResolvContent(config.ProfileHost); !strings.Contains(got, "nameserver") {
		t.Fatalf("host: %q", got)
	}
}

func TestResolvFileReportsTempDirFailure(t *testing.T) {
	// A missing temporary directory makes os.CreateTemp fail.
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	f, err := ResolvFile("nameserver 127.0.0.1\n")
	if err == nil {
		if f != nil {
			f.Close()
		}
		t.Fatal("ResolvFile must fail when the temporary directory does not exist")
	}
	if f != nil {
		f.Close()
		t.Fatal("ResolvFile must not return a file when it fails")
	}
}

func TestFindCmdShimTarget(t *testing.T) {
	// A pnpm shell shim carries a trailing "# cmd-shim-target=..." comment
	// that names the real binary it execs.
	shim := filepath.Join(t.TempDir(), "bin", "opencode")
	if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	target := "/home/gustavo/.local/share/pnpm/global/v11/abc/node_modules/@opencode/cli/./bin/opencode.exe"
	content := fmt.Sprintf("#!/bin/sh\nexec %s \"$@\"\n# cmd-shim-target=%s\n", target, target)
	if err := os.WriteFile(shim, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	got := findCmdShimTarget(shim)
	if got != target {
		t.Fatalf("findCmdShimTarget = %q, want %q", got, target)
	}

	// A plain script has no shim target.
	plain := filepath.Join(t.TempDir(), "plain.sh")
	if err := os.WriteFile(plain, []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findCmdShimTarget(plain); got != "" {
		t.Fatalf("findCmdShimTarget(plain) = %q, want empty", got)
	}

	// A missing file yields no target.
	if got := findCmdShimTarget(filepath.Join(t.TempDir(), "does-not-exist")); got != "" {
		t.Fatalf("findCmdShimTarget(missing) = %q, want empty", got)
	}
}

func TestExtraCommandMountPnpmShimMountsTargetDir(t *testing.T) {
	layout := testLayout(t)
	project := t.TempDir()

	// A pnpm shim whose real binary lives outside the project and host state.
	binDir := filepath.Join(t.TempDir(), "pnpm", "global", "v11", "abc", "node_modules", "@opencode", "cli", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realBin := filepath.Join(binDir, "opencode.exe")
	if err := os.WriteFile(realBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(t.TempDir(), "bin", "opencode")
	if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf("#!/bin/sh\nexec %s \"$@\"\n# cmd-shim-target=%s\n", realBin, realBin)
	if err := os.WriteFile(shim, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	got, ok := extraCommandMount(shim, project, layout)
	if !ok {
		t.Fatalf("extraCommandMount rejected the pnpm shim")
	}
	want := []string{shim, binDir}
	if len(got) != len(want) {
		t.Fatalf("extraCommandMount = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("extraCommandMount[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestExtraCommandMountPlainCommand(t *testing.T) {
	layout := testLayout(t)
	project := t.TempDir()

	// A plain command under /tmp is not a shim: only itself is mounted.
	cmd := filepath.Join(t.TempDir(), "cmd")
	if err := os.WriteFile(cmd, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, ok := extraCommandMount(cmd, project, layout)
	if !ok {
		t.Fatalf("extraCommandMount rejected a plain command")
	}
	if len(got) != 1 || got[0] != cmd {
		t.Fatalf("extraCommandMount = %v, want [%s]", got, cmd)
	}
}

func TestBuildArgsMountsPnpmShimTargetDir(t *testing.T) {
	layout := testLayout(t)
	project := t.TempDir()

	binDir := filepath.Join(t.TempDir(), "pnpm", "global", "v11", "abc", "node_modules", "@opencode", "cli", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realBin := filepath.Join(binDir, "opencode.exe")
	if err := os.WriteFile(realBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(t.TempDir(), "bin", "opencode")
	if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf("#!/bin/sh\nexec %s \"$@\"\n# cmd-shim-target=%s\n", realBin, realBin)
	if err := os.WriteFile(shim, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	// Put the shim on PATH so resolveCommand finds it.
	t.Setenv("PATH", filepath.Dir(shim)+":"+os.Getenv("PATH"))

	args, err := BuildArgs(Options{
		ProjectDir: project,
		Profile:    config.ProfileHost,
		Layout:     layout,
		Env: []string{
			"HOME=" + layout.Home,
			"TMPDIR=/tmp",
			"XDG_CONFIG_HOME=" + layout.InsideConfigHome,
		},
		EnvFile:    layout.InsideEnvFile,
		Command:    []string{"opencode"},
		SelfPath:   "/usr/bin/asb",
		ResolvDest: "/etc/resolv.conf",
		GitMode:    config.GitModeOff,
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, "\n")
	if !strings.Contains(joined, shim) {
		t.Fatalf("shim not bind-mounted:\n%s", joined)
	}
	if !strings.Contains(joined, binDir) {
		t.Fatalf("shim target directory not bind-mounted:\n%s", joined)
	}
}
