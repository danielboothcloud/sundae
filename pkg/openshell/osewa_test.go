package openshell

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// allScripts are the shell scripts Sundae runs in sandboxes.
var allScripts = map[string]string{
	uploadBeginName:      uploadBeginScript,
	uploadChunkName:      uploadChunkScript,
	uploadEndName:        uploadEndScript,
	osewaProbeName:       osewaProbeScript,
	osewaInstallName:     osewaInstallScript,
	osewaServerName:      osewaServerScript,
	osewaEnrollName:      osewaEnrollScript,
	osewaHostsName:       osewaHostsScript,
	osewaListName:        osewaListScript,
	osewaStatusName:      osewaStatusScript,
	osewaNewName:         osewaNewScript,
	gitCredentialsName:   gitCredentialsScript,
	gitIdentityName:      gitIdentityScript,
	gitIdentityCloneName: gitIdentityCloneScript,
	forgeRemotesName:     forgeRemotesScript,
	loginEnvName:         loginEnvScript,
}

func TestScriptsParse(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	for name, script := range allScripts {
		if out, err := exec.CommandContext(t.Context(), sh, "-n", "-c", script, name).CombinedOutput(); err != nil {
			t.Errorf("%s: %v: %s", name, err, out)
		}
		// Secrets never reach a script as an argument.
		if regexp.MustCompile(`\$\{?SUNDAE_[A-Z_]+`).MatchString(script) {
			for _, v := range regexp.MustCompile(`\$\{?(SUNDAE_[A-Z_]+)`).FindAllStringSubmatch(script, -1) {
				switch v[1] {
				case "SUNDAE_OSEWA_KEY", "SUNDAE_OSEWA_HOSTS", "SUNDAE_GITCONFIG", "SUNDAE_FORGE_ENV", "SUNDAE_CREDENTIALS_STDIN",
					"SUNDAE_GIT_USER_NAME", "SUNDAE_GIT_USER_EMAIL", "SUNDAE_JJ_USER_NAME", "SUNDAE_JJ_USER_EMAIL":
				default:
					t.Errorf("%s reads unexpected variable %s", name, v[1])
				}
			}
		}
	}
}

// The credential script, run for real: private files, the git config
// included once from ~/.gitconfig, which git then applies to the clone URL
// and each forge's URL only. The contents come from the environment
// (OpenShell) or standard input (pod, docker).
func TestGitCredentialsScript(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	home := t.TempDir()
	dir := filepath.Join(home, "tmp", "sundae")
	file := filepath.Join(dir, "gitconfig")
	envFile := filepath.Join(dir, "forge-env")
	forges := []forgeCredential{
		{forge: "github", kind: "github", url: "https://github.com", token: "gh-secret"},
		{forge: "gitlab", kind: "gitlab", url: "https://gitlab.example.com", token: "gl-'secret"},
	}
	run := func(content string, stdin bool) {
		t.Helper()
		fc, _ := forgeGitConfig(forges)
		fe, _ := forgeEnv(forges)
		cmd := exec.CommandContext(t.Context(), "sh", "-c", gitCredentialsScript, gitCredentialsName, dir, file, envFile)
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		if stdin {
			cmd.Env = append(cmd.Env, "SUNDAE_CREDENTIALS_STDIN=1")
			cmd.Stdin = strings.NewReader(execEnvValue(content+fc) + "\n" + execEnvValue(fe) + "\n")
		} else {
			cmd.Env = append(cmd.Env, "SUNDAE_GITCONFIG="+execEnvValue(content+fc), "SUNDAE_FORGE_ENV="+execEnvValue(fe))
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	run(gitCredentialConfig("http://sundae.svc:23232", "alice", "first"), false)
	run(gitCredentialConfig("http://sundae.svc:23232", "alice", "second"), true)

	st, err := os.Stat(dir)
	if err != nil || st.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode = %v, err = %v", st.Mode(), err)
	}
	for _, f := range []string{file, envFile} {
		if st, err := os.Stat(f); err != nil || st.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, err = %v", f, st.Mode(), err)
		}
	}
	gitconfig, err := os.ReadFile(filepath.Join(home, ".gitconfig"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(gitconfig), file) != 1 || strings.Contains(string(gitconfig), "Basic") {
		t.Fatalf(".gitconfig = %q", gitconfig)
	}

	git := func(args ...string) string {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		// Run outside any repository so only the global config is read
		// (CI checkouts carry their own http.extraheader in .git/config).
		cmd.Dir = home
		cmd.Env = []string{
			"HOME=" + home, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1",
			"GIT_CEILING_DIRECTORIES=" + filepath.Dir(home),
		}
		out, _ := cmd.Output()
		return strings.TrimSpace(string(out))
	}
	basic := func(s string) string { return "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(s)) }
	for u, want := range map[string]string{
		"http://sundae.svc:23232/r.git":               basic("alice:second"),
		"https://github.com/o/r.git":                  basic("x-access-token:gh-secret"),
		"https://gitlab.example.com/g/sub/p.git":      basic("oauth2:gl-'secret"),
		"https://api.github.com/repos/o/r":            "",
		"https://evil.example.com/github.com/o/r.git": "",
		"http://github.com/o/r.git":                   "",
	} {
		if got := git("config", "--get-urlmatch", "http.extraHeader", u); got != want {
			t.Errorf("header for %s = %q, want %q", u, got, want)
		}
	}

	// The session's shell sources the forge env file.
	out, err := exec.CommandContext(t.Context(), "sh", "-c", `. "$1"; printf '%s|%s|%s|%s' "$GH_TOKEN" "$GITLAB_TOKEN" "$GITLAB_HOST" "${GH_HOST-unset}"`, "x", envFile).Output()
	if err != nil || string(out) != "gh-secret|gl-'secret|gitlab.example.com|unset" {
		t.Fatalf("forge env = %q, %v", out, err)
	}
}

func TestNewOsewaKey(t *testing.T) {
	pub, keyPEM, err := newOsewaKey()
	if err != nil {
		t.Fatal(err)
	}
	block, rest := pem.Decode([]byte(keyPEM))
	if block == nil || block.Type != "PRIVATE KEY" || len(rest) != 0 {
		t.Fatalf("key = %q", keyPEM)
	}
	// osewa writes and reads the 48-byte PKCS#8 v1 form: a fixed 16-byte
	// prefix and the 32-byte seed (crates/auth/src/keys.rs PKCS8_PREFIX).
	prefix := []byte{0x30, 0x2e, 0x02, 0x01, 0x00, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x70, 0x04, 0x22, 0x04, 0x20}
	if len(block.Bytes) != 48 || string(block.Bytes[:16]) != string(prefix) {
		t.Fatalf("DER = % x", block.Bytes)
	}
	sk, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(pub)
	if err != nil || string(raw) != string(sk.(ed25519.PrivateKey).Public().(ed25519.PublicKey)) {
		t.Fatalf("public key %q does not match", pub)
	}
}

func TestOsewaArch(t *testing.T) {
	for machine, want := range map[string]string{"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"} {
		if got, err := osewaArch(machine); err != nil || got != want {
			t.Errorf("osewaArch(%q) = %q, %v", machine, got, err)
		}
	}
	if _, err := osewaArch("armv7l"); err == nil {
		t.Error("armv7l accepted")
	}
}

func TestOsewaAttachCommand(t *testing.T) {
	got := strings.Join(OsewaAttachCommand("/usr/local/bin/osewa", "abc"), " ")
	if got != "/usr/local/bin/osewa attach --take --predict never sandbox abc" {
		t.Fatalf("attach = %q", got)
	}
}

// The pinned osewa release is the same in the code and in both
// Containerfiles that install it.
func TestOsewaPinMatchesContainerfiles(t *testing.T) {
	for _, p := range []string{"../../Containerfile", "../../deploy/sandbox/Containerfile"} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for arg, want := range map[string]string{
			"OSEWA_VERSION":      OsewaVersion,
			"OSEWA_SHA256_AMD64": OsewaSHA256LinuxAMD64,
			"OSEWA_SHA256_ARM64": OsewaSHA256LinuxARM64,
		} {
			m := regexp.MustCompile(`(?m)^ARG ` + arg + `=(\S+)$`).FindSubmatch(b)
			if m == nil || string(m[1]) != want {
				t.Errorf("%s: ARG %s = %q, want %q", p, arg, m, want)
			}
		}
	}
}
