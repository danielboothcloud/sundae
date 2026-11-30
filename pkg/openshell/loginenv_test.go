package openshell

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielboothcloud/sundae/pkg/config"
	"github.com/danielboothcloud/sundae/pkg/proto"
)

func TestParseLoginEnv(t *testing.T) {
	for _, tc := range []struct {
		out     string
		want    string
		wantErr string
	}{
		{out: loginEnvMarker + "/home/u/.config\n", want: "/home/u/.config"},
		// Text from the login files comes first.
		{out: "Welcome\nlast login\n\n" + loginEnvMarker + "/home/u/.config\n", want: "/home/u/.config"},
		{out: "\n" + loginEnvMarker + "\n", want: ""},
		{out: loginEnvMarker + "relative/dir\n", wantErr: "not an absolute path"},
		{out: "", wantErr: "unexpected output"},
		{out: "Welcome\n", wantErr: "unexpected output"},
	} {
		got, err := parseLoginEnv(tc.out)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseLoginEnv(%q) err = %v, want %q", tc.out, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseLoginEnv(%q): %v", tc.out, err)
			continue
		}
		if v, set := got["XDG_CONFIG_HOME"]; v != tc.want || set != (tc.want != "") {
			t.Errorf("parseLoginEnv(%q) = %v, want XDG_CONFIG_HOME %q", tc.out, got, tc.want)
		}
	}
}

// The script, run for real: a login shell reads ~/.profile, which may print
// text and set XDG_CONFIG_HOME, and the value comes back on the last line.
func TestLoginEnvScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	for profile, want := range map[string]string{
		"echo Welcome\nXDG_CONFIG_HOME=/home/u/.config; export XDG_CONFIG_HOME\n": "/home/u/.config",
		"echo Welcome\nunset XDG_CONFIG_HOME\n":                                   "",
	} {
		home := t.TempDir()
		if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(profile), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "sh", "-c", loginEnvScript, loginEnvName)
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		got, err := parseLoginEnv(string(out))
		if err != nil {
			t.Fatalf("%v (output %q)", err, out)
		}
		if got["XDG_CONFIG_HOME"] != want {
			t.Errorf("profile %q: XDG_CONFIG_HOME = %q, want %q (output %q)", profile, got["XDG_CONFIG_HOME"], want, out)
		}
	}
}

// The login shell's XDG_CONFIG_HOME reaches every script that writes jj's
// repository config, and only those.
func TestStartLoginConfigEnv(t *testing.T) {
	ctx := context.Background()
	const xdg = "/home/jane/.config"
	cfg := newHarnessConfig()
	withForges(t, cfg)
	h := newHarnessWith(t, cfg)
	h.exec.loginXDG = xdg
	id := config.GitIdentity{Name: "Jane", Email: "jane@example.com"}

	s, err := h.mgr.Start(ctx, StartOptions{User: alice, Repos: []RepoSpec{
		{Name: "github/me/tool", VCS: proto.VCSGit, Forge: ghRemote, GitIdentity: id},
		{Name: "plain", VCS: proto.VCSJJ},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if n := h.exec.count(s.Sandbox, loginEnvName); n != 1 {
		t.Fatalf("login shells = %d, want 1", n)
	}
	for _, c := range h.exec.clones() {
		if c.opts.Env["XDG_CONFIG_HOME"] != xdg || c.opts.Env["HOME"] != SandboxRoot {
			t.Errorf("clone %q env = %v", c.command, c.opts.Env)
		}
	}
	for _, name := range []string{forgeRemotesName, gitIdentityName} {
		if c := h.exec.last(s.Sandbox, name); c.opts.Env["XDG_CONFIG_HOME"] != xdg || c.opts.Env["HOME"] != SandboxRoot {
			t.Errorf("%s env = %v", name, c.opts.Env)
		}
	}
	// osewa keeps its state under HOME=/sandbox.
	for _, name := range []string{osewaProbeName, osewaServerName, osewaNewName} {
		if v, set := h.exec.last(s.Sandbox, name).opts.Env["XDG_CONFIG_HOME"]; set {
			t.Errorf("%s got XDG_CONFIG_HOME %q", name, v)
		}
	}

	// Every attach reads it again.
	if _, err := h.mgr.Resume(ctx, StartOptions{User: alice, Repos: []RepoSpec{{Name: "plain", VCS: proto.VCSJJ}}}); err != nil {
		t.Fatal(err)
	}
	if n := h.exec.count(s.Sandbox, loginEnvName); n != 2 {
		t.Fatalf("login shells after attach = %d, want 2", n)
	}
}

// A login shell without XDG_CONFIG_HOME leaves jj's default directory.
func TestStartLoginConfigEnvUnset(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	if _, err := h.mgr.Start(ctx, StartOptions{User: alice, Repo: "r", VCS: proto.VCSJJ}); err != nil {
		t.Fatal(err)
	}
	clones := h.exec.clones()
	if len(clones) != 1 {
		t.Fatalf("clones = %v", clones)
	}
	if v, set := clones[0].opts.Env["XDG_CONFIG_HOME"]; set {
		t.Fatalf("clone got XDG_CONFIG_HOME %q", v)
	}
}

// A failing login shell is a warning: the session starts, and the scripts
// keep jj's default directory.
func TestStartLoginConfigEnvFailureIsAWarning(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	h.exec.loginExit = 1
	h.exec.loginXDG = "/home/jane/.config"
	var progress bytes.Buffer
	s, err := h.mgr.Start(ctx, StartOptions{User: alice, Repo: "r", VCS: proto.VCSJJ,
		GitIdentity: config.GitIdentity{Name: "Jane", Email: "jane@example.com"}, Progress: &progress})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(progress.String(), "Warning: could not read XDG_CONFIG_HOME from a login shell") ||
		!strings.Contains(progress.String(), "boom") {
		t.Fatalf("progress = %q", progress.String())
	}
	for _, name := range []string{gitIdentityCloneName, gitIdentityName} {
		if v, set := h.exec.last(s.Sandbox, name).opts.Env["XDG_CONFIG_HOME"]; set {
			t.Errorf("%s got XDG_CONFIG_HOME %q", name, v)
		}
	}
	if s.OsewaID == "" {
		t.Fatal("no program started")
	}
}

// Without checkouts there is nothing to configure, and no login shell.
func TestCheckoutEnvWithoutCheckouts(t *testing.T) {
	h := newHarness(t)
	if env := h.mgr.checkoutEnv(context.Background(), "sd-x", 0, &bytes.Buffer{}); env != nil {
		t.Fatalf("env = %v", env)
	}
	if len(h.exec.runs) != 0 {
		t.Fatalf("runs = %v", h.exec.runs)
	}
}
