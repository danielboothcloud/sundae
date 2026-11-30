package openshell

import (
	"context"
	"fmt"
	"io"
	"maps"
	"path"
	"strings"
	"time"
)

// The jj config directory of a sandbox's login shells.
//
// jj keeps a repository's config (`jj config set --repo`: the git identity,
// git.push, git.fetch) outside the repository, under
// $XDG_CONFIG_HOME/jj/repos/<id>/, or $HOME/.config/jj/repos/<id>/ without
// XDG_CONFIG_HOME. Sundae's scripts run without a login shell, so they see
// only HOME=/sandbox. An image whose login files set XDG_CONFIG_HOME (for
// example to a directory outside /sandbox) would otherwise make jj in the
// session's shells read another directory than the one Sundae wrote.
//
// So on every start and attach Sundae runs one login shell, reads its
// XDG_CONFIG_HOME, and gives that value to the scripts that clone a
// checkout and write its config. Only this one variable is taken: PATH,
// osewa's state and the output the other scripts print stay as they are.
const (
	loginEnvName = "sundae-login-env"
	// loginEnvMarker starts the line with the value; text that the login
	// files print comes before it.
	loginEnvMarker = "sundae-xdg-config-home="
	// No arguments. Runs a login shell with no input, which prints the
	// marker line last.
	loginEnvScript = `exec sh -l -c 'printf "\n%s%s\n" "$1" "${XDG_CONFIG_HOME-}"' ` + loginEnvName + ` '` + loginEnvMarker + `' </dev/null`
	// loginEnvTimeout bounds the login shell, whose files Sundae does not
	// control.
	loginEnvTimeout = 20 * time.Second
)

// loginConfigEnv returns the exec environment that gives the checkout
// scripts the XDG_CONFIG_HOME of a login shell in sandbox: empty when the
// login shell does not set it, which keeps jj's default ($HOME/.config).
func (m *Manager) loginConfigEnv(ctx context.Context, sandbox string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, loginEnvTimeout)
	defer cancel()
	out, err := m.script(ctx, sandbox, loginEnvName, loginEnvScript, nil)
	if err != nil {
		return nil, err
	}
	return parseLoginEnv(out)
}

// checkoutEnv is loginConfigEnv for the n checkouts of a start or attach:
// nil without checkouts, and nil after a failure, which is a warning and
// leaves the scripts with jj's default directory, as before.
func (m *Manager) checkoutEnv(ctx context.Context, sandbox string, n int, progress io.Writer) map[string]string {
	if n == 0 {
		return nil
	}
	env, err := m.loginConfigEnv(ctx, sandbox)
	if err != nil {
		m.logger.Warn("cannot read the login shell's XDG_CONFIG_HOME", "sandbox", sandbox, "err", err)
		fmt.Fprintf(progress, "Warning: could not read XDG_CONFIG_HOME from a login shell; jj in the session may not see the repository config: %v\n", err) //nolint:errcheck
		return nil
	}
	return env
}

// parseLoginEnv reads the output of loginEnvScript.
func parseLoginEnv(out string) (map[string]string, error) {
	v, ok := strings.CutPrefix(lastLine(out), loginEnvMarker)
	if !ok {
		return nil, fmt.Errorf("session: %s: unexpected output %q", loginEnvName, trimOutput([]byte(out)))
	}
	if v == "" {
		return map[string]string{}, nil
	}
	// The XDG Base Directory specification ignores a relative path.
	if !path.IsAbs(v) {
		return nil, fmt.Errorf("session: %s: XDG_CONFIG_HOME %q is not an absolute path", loginEnvName, v)
	}
	return map[string]string{"XDG_CONFIG_HOME": v}, nil
}

// withEnv returns a copy of env with extra added; extra wins.
func withEnv(env, extra map[string]string) map[string]string {
	out := maps.Clone(env)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, extra)
	return out
}
