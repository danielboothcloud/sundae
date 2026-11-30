# Sundae

Sundae is a self-hostable Git server for the command line, with sandboxed agent
sessions (Kubernetes Pods, Docker containers or OpenShell sandboxes), forges and
notifications.

Sundae is a fork of [Soft Serve](https://github.com/charmbracelet/soft-serve)
by [Charm](https://charm.sh), released under the same MIT license. The Git
server, the SSH TUI and most of the repository management come from Soft Serve;
see [License](#license).

- Easy to navigate TUI available over SSH
- Clone repos over SSH, HTTP, or Git protocol
- Git LFS support with both HTTP and SSH backends
- Manage repos with SSH
- Create repos on demand with SSH or `git push`
- Browse repos, files and commits with SSH-accessible UI
- Print files over SSH with or without syntax highlighting and line numbers
- Easy access control
  - SSH authentication using public keys
  - Allow/disallow anonymous access
  - Add collaborators with SSH public keys
  - Repos can be public or private
  - User access tokens

## Trying it out

Once a server is running (see [Setting up a server](#setting-up-a-server))
and has a repository named `sundae` (push this one to it, for example), try
some of the following commands against it:

```bash
# Jump directly to a repo in the TUI
ssh localhost -p 23231 -t sundae

# Print out a directory tree for a repo
ssh localhost -p 23231 repo tree sundae

# Print a specific file
ssh localhost -p 23231 repo blob sundae cmd/sundae/main.go

# Print a file with syntax highlighting and line numbers
ssh localhost -p 23231 repo blob sundae cmd/sundae/main.go -c -l
```

Or you can use Sundae to browse local repositories using `sundae browse
[directory]` or running `sundae` within a Git repository.

## Installation

Sundae is a single binary called `sundae`. No prebuilt binaries, packages or
images are published; build it from source (Go 1.26.6 or later):

```bash
git clone <this repository> sundae
cd sundae
go build -o sundae ./cmd/sundae
```

To run it in a container or on Kubernetes, build the image from the
[`Containerfile`](Containerfile) and deploy it with the Helm chart in
[`helm/sundae`](helm/sundae/README.md), which sets up agent sessions too: the
pod runtime's RBAC and storage, or the OpenShell gateway and Agent Sandbox. [docker.md](docker.md) shows how to run the
image with Docker or Podman.

## Setting up a server

Make sure `git` is installed, then run `sundae serve`. That’s it.

This will create a `data` directory that will store all the repos, ssh keys,
and database.

By default, program configuration is stored within the `data` directory. But,
this can be overridden by setting a custom path to a config file with `SUNDAE_CONFIG_LOCATION`
that is pre-created. If a config file pointed to by `SUNDAE_CONFIG_LOCATION`,
the default location within the `data` dir is used for generating a default config.

To change the default data path use `SUNDAE_DATA_PATH` environment variable.

```sh
SUNDAE_DATA_PATH=/var/lib/sundae sundae serve
```

When you run Sundae for the first time, make sure you have the
`SUNDAE_INITIAL_ADMIN_KEYS` environment variable is set to your ssh
authorized key. Any added key to this variable will be treated as admin with
full privileges.

Using this environment variable, Sundae will create a new `admin` user that
has full privileges. You can rename and change the user settings later.

If you'd like a repository to exist the moment the server finishes booting,
with no human logging in to run `repo create`, set `SUNDAE_DEFAULT_REPO`
to a repository name. This is useful for GitOps tools like ArgoCD that need a
git remote to point at as part of their own bootstrap (e.g. from a Helm chart
or Terraform apply):

```sh
SUNDAE_INITIAL_ADMIN_KEYS="$(cat ~/.ssh/id_ed25519.pub)" \
SUNDAE_DEFAULT_REPO=gitops \
  sundae serve
```

The repository is created empty and public, exactly as if a human had run
`repo create gitops` with no flags; only its *existence* is guaranteed on
boot, not its reachability, which is still governed entirely by the
`anon-access`/`allow-keyless` settings described below. Booting again against
the same data directory is a no-op if the repository already exists.

Check out [Systemd](systemd.md) on how to run Sundae as a service using
Systemd.

### Server Configuration

Once you start the server for the first time, the settings will be in
`config.yaml` under your data directory. The default `config.yaml` is
self-explanatory and will look like this:

```yaml
# Sundae Server configurations

# The name of the server.
# This is the name that will be displayed in the UI.
name: "Sundae"

# Log format to use. Valid values are "json", "logfmt", and "text".
log_format: "text"

# The SSH server configuration.
ssh:
  # The address on which the SSH server will listen.
  listen_addr: ":23231"

  # The public URL of the SSH server.
  # This is the address that will be used to clone repositories.
  public_url: "ssh://localhost:23231"

  # The path to the SSH server's private key.
  key_path: "ssh/sundae_host"

  # The path to the SSH server's client private key.
  # This key will be used to authenticate the server to make git requests to
  # ssh remotes.
  client_key_path: "ssh/sundae_client"

  # The maximum number of seconds a connection can take.
  # A value of 0 means no timeout.
  max_timeout: 0

  # The number of seconds a connection can be idle before it is closed.
  idle_timeout: 120

# The Git daemon configuration.
git:
  # The address on which the Git daemon will listen.
  listen_addr: ":9418"

  # The maximum number of seconds a connection can take.
  # A value of 0 means no timeout.
  max_timeout: 0

  # The number of seconds a connection can be idle before it is closed.
  idle_timeout: 3

  # The maximum number of concurrent connections.
  max_connections: 32

# The HTTP server configuration.
http:
  # The address on which the HTTP server will listen.
  listen_addr: ":23232"

  # The path to the TLS private key.
  tls_key_path: ""

  # The path to the TLS certificate.
  tls_cert_path: ""

  # The public URL of the HTTP server.
  # This is the address that will be used to clone repositories.
  # Make sure to use https:// if you are using TLS.
  public_url: "http://localhost:23232"

  # The cross-origin request security options
  cors:
    # The allowed cross-origin headers
    allowed_headers:
      - "Accept"
      - "Accept-Language"
      - "Content-Language"
      - "Content-Type"
      - "Origin"
      - "X-Requested-With"
      - "User-Agent"
      - "Authorization"
      - "Access-Control-Request-Method"
      - "Access-Control-Allow-Origin"

    # The allowed cross-origin URLs
    allowed_origins:
      - "http://localhost:23232" # always allowed
      # - "https://example.com"

    # The allowed cross-origin methods
    allowed_methods:
      - "GET"
      - "HEAD"
      - "POST"
      - "PUT"
      - "OPTIONS"

# The database configuration.
db:
  # The database driver to use.
  # Valid values are "sqlite" and "postgres".
  driver: "sqlite"
  # The database data source name.
  # This is driver specific and can be a file path or connection string.
  # Make sure foreign key support is enabled when using SQLite.
  data_source: "sundae.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"

# Git LFS configuration.
lfs:
  # Enable Git LFS.
  enabled: true
  # Enable Git SSH transfer.
  ssh_enabled: false

# Cron job configuration
jobs:
  mirror_pull: "@every 10m"

# GitHub and GitLab accounts to import from and sync with. See "Forges".
#forges:
#  - name: github
#    kind: github
#    token_file: /etc/sundae/secrets/github-token
#    ssh_key_file: /etc/sundae/secrets/github-ssh/ssh-privatekey  # git over SSH (optional)
#    include: ["me/*"]
#    sync: 10m
#    git_identity:              # commits in sessions of this forge's repos
#      name: Jane Doe
#      email: 12345+jane@users.noreply.github.com

# Agent session status, idle suspend, profiles and git identity. See "OpenShell
# Agent Sessions".
#sessions:
#  status:
#    poll_interval: 10s
#  suspend:
#    enabled: true
#    after: 30m
#  signals:
#    keep: 1000
#  runtime: openshell          # where sessions run; see "Session runtimes"
#  profiles:
#    claude:
#      image: ghcr.io/example/agent-claude:latest
#      command: claude
#      openshell:
#        runtime_class: kata-containers  # empty: openshell.runtime_class
#  repos:
#    "infra/*":
#      profile: claude
#  git_identity:                # commits in sessions of other repositories
#    name: Jane Doe
#    email: jane@example.com

# Templates for new repositories. See "Project templates and profiles".
#projects:
#  templates:
#    go-service:
#      repo: templates/go-service
#      ref: main
#      description: Go service with a Containerfile and CI
#      profile: claude

# Notifications about agent sessions, through ntfy. See "Notifications".
#notifications:
#  "on": [blocked, done, error]
#  debounce: 30s
#  ntfy:
#    enabled: true
#    url: https://ntfy.sh
#    topic: my-unguessable-topic
#    token_file: /etc/sundae/secrets/ntfy-token

# The stats server configuration.
stats:
  # The address on which the stats server will listen.
  listen_addr: ":23233"
# Additional admin keys.
#initial_admin_keys:
#  - "ssh-rsa AAAAB3NzaC1yc2..."

# Override the anon-access and allow-keyless settings below (normally
# managed at runtime via the `settings` command and stored in the
# database). If set, these always take precedence over the database, for
# as long as they remain set -- not just on first run. This is intended for
# scripted, non-production bootstrapping (e.g. spinning up a throwaway
# server for local dev tooling), not for production use.
#anon_access: "admin-access"
#allow_keyless: true

# Repository name to create on boot if it does not already exist.
# Leave empty to disable.
#default_repo: ""
```

You can also use environment variables, to override these settings. All server
settings environment variables start with `SUNDAE_` followed by the setting
name all in uppercase. Here are some examples:

- `SUNDAE_NAME`: The name of the server that will appear in the TUI
- `SUNDAE_SSH_LISTEN_ADDR`: SSH listen address
- `SUNDAE_SSH_KEY_PATH`: SSH host key-pair path
- `SUNDAE_HTTP_LISTEN_ADDR`: HTTP listen address
- `SUNDAE_HTTP_PUBLIC_URL`: HTTP public URL used for cloning
- `SUNDAE_GIT_MAX_CONNECTIONS`: The number of simultaneous connections to git daemon
- `SUNDAE_ANON_ACCESS`: Overrides the `anon-access` setting (see [Authentication](#authentication))
- `SUNDAE_ALLOW_KEYLESS`: Overrides the `allow-keyless` setting (see [Authentication](#authentication))
- `SUNDAE_DEFAULT_REPO`: Repository name to create on boot if missing
- `SUNDAE_FORGES_0_NAME`, `SUNDAE_FORGES_0_KIND`, ...: The first entry of `forges` (see [Forges](#forges)); list values are comma-separated; `SUNDAE_FORGES_0_GIT_IDENTITY_NAME` and `..._EMAIL` set its `git_identity`
- `SUNDAE_SESSIONS_GIT_IDENTITY_NAME`, `SUNDAE_SESSIONS_GIT_IDENTITY_EMAIL`: `sessions.git_identity` (see [Agent Sessions](#agent-sessions), "Git identity")
- `SUNDAE_NOTIFICATIONS_ON`, `SUNDAE_NOTIFICATIONS_NTFY_ENABLED`, ...: The `notifications` section (see [Notifications](#notifications)); `on` is comma-separated
- `SUNDAE_JJ_PATH`: The jj binary for the TUI's Changes tab of jj repositories (default: `jj` from `PATH`); `off` shows them with the git log (see [Jujutsu (jj) Repositories](#jujutsu-jj-repositories))

#### Database Configuration

Sundae supports both SQLite and Postgres for its database. Like all other Sundae settings, you can change the database _driver_ and _data source_ using either `config.yaml` or environment variables. The default config uses SQLite as the default database driver.

To use Postgres as your database, first create a Sundae database:

```sh
psql -h<hostname> -p<port> -U<user> -c 'CREATE DATABASE sundae'
```

Then set the database _data source_ to point to your Postgres database. For instance, if you're running Postgres locally, using the default user `postgres` and using a database name `sundae`, you would have this config in your config file or environment variable:

```
db:
  driver: "postgres"
  data_source: "postgres://postgres@localhost:5432/sundae?sslmode=disable"
```

Environment variables equivalent:

```sh
SUNDAE_DB_DRIVER=postgres \
SUNDAE_DB_DATA_SOURCE="postgres://postgres@localhost:5432/sundae?sslmode=disable" \
sundae serve
```

You can specify a database connection password in the _data source_ url. For example, `postgres://myuser:dbpass@localhost:5432/my_sundae_db`.

#### LFS Configuration

Sundae supports both Git LFS [HTTP](https://github.com/git-lfs/git-lfs/blob/main/docs/api/README.md) and [SSH](https://github.com/git-lfs/git-lfs/blob/main/docs/proposals/ssh_adapter.md) protocols out of the box, there is no need to do any extra set up.

Use the `lfs` config section to customize your Git LFS server.

> **Note**: The pure-SSH transfer is disabled by default.

#### Agent Sessions

Sundae can start and resume agent sessions in sandboxes: a Kubernetes Pod, a
Docker container or an [NVIDIA OpenShell](https://github.com/NVIDIA/OpenShell)
sandbox per session (see "Session runtimes"). Each
session has its own sandbox holding one or more repositories, each cloned
into `/sandbox/<repo>`. The session's program (a shell by default, or an
agent) runs inside an [osewa](https://github.com/rjyo/osewa) session, in the
checkout of its only repository, else in `/sandbox`, so it keeps running
after your SSH connection closes. Your SSH terminal is bridged to it:

```sh
ssh -t -p 23231 localhost session start icecream                    # create or resume the session "icecream" holding the repository, then attach
ssh -t -p 23231 localhost session new bundle --repo app --repo lib  # a session holding several repositories
ssh -t -p 23231 localhost session start icecream --name review      # a second session of the same repository
ssh -t -p 23231 localhost session start icecream --profile claude   # create from a profile (see below)
ssh -t -p 23231 localhost session start icecream --image my/img     # image used only when the sandbox is first created
ssh    -p 23231 localhost session start icecream -n bg --detach     # create or resume without attaching (no -t needed)
ssh -t -p 23231 localhost session attach review                     # attach to an existing session (resuming it if suspended)
ssh    -p 23231 localhost session repos bundle                      # the session's repositories
ssh    -p 23231 localhost session repos bundle add docs             # clone another repository into it
ssh    -p 23231 localhost session repos bundle remove lib           # take one out (its checkout stays)
ssh    -p 23231 localhost session ls                                # your sessions, with what each agent is doing
ssh    -p 23231 localhost session ls --json                         # the same as JSON
ssh    -p 23231 localhost session signals                           # what your sessions reported, newest first
ssh    -p 23231 localhost session signals --attention --follow      # keep printing what needs you (Ctrl-C to stop)
ssh    -p 23231 localhost session suspend review                    # stop that session's sandbox now, keeping its storage
ssh    -p 23231 localhost session resume review                     # start it again without attaching
ssh    -p 23231 localhost session save-private review               # save its private files (forge-linked repositories)
ssh    -p 23231 localhost session delete review                     # delete its sandbox and storage, and revoke its token
```

**Sessions and repositories.** A session is named (1 to 32 lowercase
letters, digits and hyphens) and its name is unique per user. `session new
NAME --repo R...` creates one holding the repositories given, in order;
`session start REPO` is the one-repository shorthand, naming the session
after the repository's last path segment (or a numbered name such as `tool-2`
when a session of that name holds other repositories), or `--name`. Starting
an existing session resumes it and adds any repository it lacks. Commands
that take `SESSION` (attach, suspend, resume, delete, repos, save-private) accept the session's
name, or a repository held by exactly one of your sessions.

Each session is its own sandbox, named `sd-` and 16 hex digits of a hash of
the user and session name: OpenShell 0.1.8 refuses sandbox names over 19
characters. The sandbox records the user, session name, profile and the
repositories it was created with as annotations; OpenShell cannot change
annotations, so after `session repos add|remove` the current list is kept in
the sandbox (`~/.config/sundae/repos`, on its storage) and the
server remembers it. After a server restart a session shows the list it was
created with until it is next started or attached. Removing a repository
leaves its checkout in `/sandbox`. A new session's profile is `--profile`,
else the first repository's own profile (`repo profile`), else the first
`sessions.repos` match among its repositories, in order. Each repository
gets the git identity of the forge it was imported from (see "Git
identity"). `session delete` deletes one session and leaves the others.

**Suspend and delete.** `session suspend` stops a session's sandbox and
keeps its storage: the pod runtime deletes the Pod and keeps its
PersistentVolumeClaim, the docker runtime stops the container and keeps its
volume, and the OpenShell runtime suspends the sandbox where the gateway's
compute driver supports it (otherwise it fails and the session keeps
running). `session attach`, `session start` and `session resume` start a
suspended session again on the kept storage. `session delete` deletes the
sandbox and its storage (the Pod and the PVC, the container and the volume,
or the OpenShell sandbox) and revokes the session's git credentials: work
that was not pushed is gone. Both save the private files of forge-linked
repositories first (see "Private paths"). Earlier releases called these
`park` and `end`; the old names are gone.

**Leave and re-attach.** `session start` and `session attach` need a
terminal, so pass `-t`; without one they fail and print the `ssh -t` command
to run instead. While attached, the bottom row of your terminal is a
status bar: the session on the left, <kbd>Ctrl-]</kbd> `sessions` on the
right; the program gets the rows above it. <kbd>Ctrl-]</kbd> leaves the
session at once and opens the Sundae **Sessions** screen on the same
connection, that session selected and `Left <session>; it keeps running.
enter goes back.` below the list: <kbd>enter</kbd> attaches to the selected
session, <kbd>q</kbd> quits (the connection ends with status 0). The program
keeps running. If the screen cannot open, `Left <session>; it keeps running.
Re-attach: session attach <name>` is printed instead. `~.` after a newline
(osewa's escape), or closing the connection, also leaves the program running
and ends the attach. The key works when the program turns on the kitty
keyboard protocol or modifyOtherKeys, and leaving resets the terminal modes
programs commonly set (alternate screen, mouse, bracketed paste, kitty
keyboard, the status bar's scroll region). The program never gets
<kbd>Ctrl-]</kbd>: to send it one, set `sessions.attach.detach_key` to
another key (`ctrl-a` and `ctrl-b` clash with screen, tmux and shell line
editing) or to `none` (`~.` still works). `sessions.attach.status_bar: false`
turns the bar off, and terminals under 5 rows get none; `session start` and
`session attach` then print `Attached to <session>. Ctrl-] opens the
Sessions screen.` first. `session attach` with no argument attaches to your
only session, or, with several, opens the Sessions screen to choose one
(without `-t`, it asks you to name one).
`session start` or `session attach` re-attaches to the same program,
starting it again only if it has exited or the sandbox was restarted. The
attach exits with the program's exit status when the program ends. A new
attach takes over from an earlier one, which stays connected as a read-only
viewer (`Ctrl-T` takes control back). You need read access to every
repository a session holds, and anonymous users can't use sessions. `session
attach` never creates a sandbox.

The feature is off by default. When it is disabled, `session` is an unknown
command. To enable it, set `sessions.runtime` to `pod` or `docker` (see
"Session runtimes"), or, for the default `openshell` runtime, set
`openshell.enabled`. With OpenShell:

```yaml
openshell:
  enabled: true
  # The OpenShell gateway gRPC address (http:// = plaintext, https:// or no scheme = TLS).
  gateway_address: "https://openshell.sundae.svc.cluster.local:8080"
  workspace: "default"
  # Sandbox image when no profile sets one. It must provide git and jj
  # (deploy/sandbox/Containerfile builds one, with osewa).
  image: "<registry>/sundae-sandbox:<tag>"
  # Kubernetes RuntimeClass of new sandboxes when no profile sets one, e.g.
  # kata-containers. Empty: the OpenShell driver's or the cluster's default
  # runtime (runc). See "Sandbox runtimes" below.
  runtime_class: ""
  # Optional bearer token for the gateway. Prefer token_file, which keeps the
  # token out of this file. Set at most one of the two.
  #token: ""
  # File holding the bearer token, e.g. mounted from a secret. Trailing
  # whitespace is trimmed. The file is read again for every session command,
  # so a token rotated in place needs no restart.
  #token_file: "/etc/openshell-token/token"
  # Client TLS files, e.g. mounted from the openshell-client-tls secret.
  tls_ca: "/etc/openshell-tls/ca.crt"
  tls_cert: "/etc/openshell-tls/tls.crt"
  tls_key: "/etc/openshell-tls/tls.key"
  insecure: false
  # Internal HTTP base URL that sandboxes use to clone and push.
  # Defaults to http.public_url.
  clone_url: "http://sundae-http.sundae.svc.cluster.local:23232"
  # Lifetime of the git token in a sandbox; renewed on every start and attach.
  token_ttl: "24h"
  # How long a session start waits for its sandbox to become ready. A first
  # start pulls the image and copies its /sandbox into the new workspace
  # volume. At least 30s.
  ready_timeout: "15m"
  # The program a session runs when no profile sets one, in /sandbox/<repo>.
  command: "bash -l"
  # OpenShell providers Sundae creates and keeps up to date on the gateway
  # (see "Declared providers" below).
  providers:
    - name: my-github
      type: github
      credentials_dir: /etc/sundae-providers/my-github  # GITHUB_TOKEN
    - name: my-claude
      type: anthropic
      credentials_dir: /etc/sundae-providers/my-claude  # ANTHROPIC_API_KEY
  providers_sync: 1m       # at least 10s
  prune_providers: false   # delete undeclared providers Sundae created
  # The policy of new sandboxes: "sundae" (OpenShell's restrictive default
  # plus egress to clone_url and network_policies)
  # or "image" (none sent; the image's /etc/openshell/policy.yaml applies).
  # See "Sandbox egress" below.
  sandbox_policy: sundae
  network_policies: []

sessions:
  # Where sessions run unless their profile says otherwise: openshell,
  # pod or docker (see "Session runtimes").
  runtime: openshell
  osewa:
    # Pinned osewa builds uploaded to sandboxes whose image lacks osewa.
    binary_dir: "/usr/local/share/sundae/osewa"
    # Loopback port of the osewa server inside each sandbox.
    port: 7322
  status:
    # How often to read each running session's status (at least 1s).
    poll_interval: 10s
  suspend:
    # Suspend idle sessions (see "Suspending idle sessions").
    enabled: true
    # Nobody attached and not working for this long.
    after: 30m
  signals:
    # How many signals `session signals` keeps, across all users, in memory.
    keep: 1000
  attach:
    # Key that leaves an attached session for the Sessions screen (see
    # "Leave and re-attach"). ctrl-<c> for c in ] \ ^ _ @ a-z, or none.
    detach_key: ctrl-]
    # Status line on the terminal's bottom row while attached.
    status_bar: true
  # Named presets for `session start --profile NAME`.
  profiles:
    claude:
      image: ghcr.io/example/agent-claude:latest  # empty: openshell.image
      command: claude                             # empty: openshell.command
      runtime: openshell                          # empty: sessions.runtime
      # Settings for profiles whose runtime is openshell.
      openshell:
        # OpenShell providers attached to this profile's sandboxes only.
        providers: [my-claude, my-github]
        # Kubernetes RuntimeClass of this profile's new sandboxes. Empty:
        # openshell.runtime_class; "default": the default runtime.
        runtime_class: kata-containers
  # The profile for sessions started without --profile, by repository glob.
  repos:
    "infra/*":
      profile: claude
  # Who commits in sessions of repositories not imported from a forge (and
  # of forges without their own git_identity). See "Git identity" below.
  git_identity:
    name: Jane Doe
    email: jane@example.com
```

The `openshell` settings and `sessions.osewa`, `sessions.status`,
`sessions.suspend`, `sessions.signals`, `sessions.attach` and
`sessions.git_identity` can also be set with `SUNDAE_OPENSHELL_*` and
`SUNDAE_SESSIONS_OSEWA_*`, `SUNDAE_SESSIONS_STATUS_*`,
`SUNDAE_SESSIONS_SUSPEND_*`, `SUNDAE_SESSIONS_SIGNALS_*`,
`SUNDAE_SESSIONS_ATTACH_*` and `SUNDAE_SESSIONS_GIT_IDENTITY_*`
environment variables (`sessions.runtime` as `SUNDAE_SESSIONS_RUNTIME`), for example
`SUNDAE_OPENSHELL_ENABLED=true` or
`SUNDAE_SESSIONS_SUSPEND_AFTER=1h` (`openshell.providers` as
`SUNDAE_OPENSHELL_PROVIDERS_<index>_<KEY>`, `CONFIG` holding `KEY=VALUE`
lines); `sessions.profiles` and
`sessions.repos` only in the file. `status.poll_interval` must be at least
`1s`, and `suspend.after` must not be shorter than it. `signals.keep` is
between 1 and 100000 (default 1000). `attach.detach_key` is `ctrl-<c>`
for `c` in `]`, `\`, `^`, `_`, `@` or `a`–`z`, or `none` (default
`ctrl-]`); `attach.status_bar` defaults to `true`
(`SUNDAE_SESSIONS_ATTACH_STATUS_BAR`). When OpenShell is
enabled, `gateway_address` and `image` are required, and a `token_file`, if
set, must be readable and not empty. Setting both `token` and `token_file` is
an error. `openshell.runtime_class` and `sessions.profiles.<name>.openshell.runtime_class`
must be empty, `default` or a Kubernetes RuntimeClass name (a DNS-1123
subdomain: lowercase letters, digits, `-` and `.`, at most 253 characters). `sundae config check` reports every problem, naming the key.

**Profiles.** A new session is created from `--profile`, else from the
repository's own profile (`repo profile`, see
[Project templates and profiles](#project-templates-and-profiles)), else from
the `sessions.repos` entry matching the repository (`*` does not cross `/`,
`**` does, case-insensitive; when several match, the one with the most
non-wildcard characters wins), else from the runtime's image (`pod.image`,
`docker.image`, else `openshell.image`) and `openshell.command`. A repository profile that is no longer configured is
skipped with a warning. `--image` overrides the image. A session keeps the
profile it was created from: `--profile` and `--image` are ignored, with a
warning, when it already exists. Profile names are DNS labels; every
`repos` entry must name a defined profile.

**Session runtimes.** `sessions.runtime` says where sessions run, and
`sessions.profiles.<name>.runtime` overrides it for one profile. A session
keeps the runtime it was created in (recorded in its sandbox's
`sundae.runtime` annotation). Runtimes:

- `openshell` (the default): sandboxes on the OpenShell gateway, configured
  by `openshell:`. Only this runtime has providers and credential
  injection, the L7 egress policy (`openshell.sandbox_policy`,
  `openshell.network_policies`) and suspend that keeps a program's memory
  (where the compute driver supports it).
- `pod`: a plain Kubernetes Pod per session, with a PersistentVolumeClaim
  mounted at `/sandbox`, configured by `pod:` (below).
- `docker`: a container per session on a Docker-compatible engine, with a
  named volume mounted at `/sandbox`, configured by `docker:` (below).

Sessions are on when `sessions.runtime` is `pod` or `docker`, or when it is
`openshell` and `openshell.enabled` is true. A profile whose runtime is
`openshell` needs `openshell.enabled`. In every runtime, sessions clone over
`openshell.clone_url` (else `http.public_url`), get git tokens valid for
`openshell.token_ttl`, and run `openshell.command` unless the profile sets
a command; osewa, signals and the TUI work the same.

**Pod runtime.** Sundae creates the Pod and the claim itself, through the
Kubernetes API (in-cluster credentials, or `pod.kubeconfig`), in
`pod.namespace` (default: Sundae's own namespace). It needs RBAC for pods,
pods/exec and persistentvolumeclaims there; the Helm chart creates it. The
terminal and every command run through `pods/exec`.

- `session suspend` deletes the Pod and keeps the claim: the session's
  program stops, `/sandbox` stays. Start, attach and resume create the Pod
  again, from the template the claim recorded, and start the program again.
  `session delete` deletes both.
- Each session's claim is provisioned dynamically through `storage_class`
  (empty: the cluster's default StorageClass), `storage_size` big, with
  `storage_access_modes` (default `[ReadWriteOnce]`; `ReadWriteMany`, or
  `ReadWriteOncePod` alone). The Helm chart can create the StorageClass
  (`podRuntime.storageClass`). With a `Retain` reclaim policy the
  PersistentVolume outlives `session delete`.
- A new claim is seeded from the image's `/sandbox` by an init container.
- The Pod runs the image with `/bin/sh` as its main process, `HOME=/sandbox`,
  no service account token and no service links.
- Settings: `image` (empty: `openshell.image`), `runtime_class` (e.g.
  `kata`), `security_context`, `pod_security_context`, `resources`,
  `storage_class`, `storage_size` (default `10Gi`), `storage_access_modes`,
  `node_selector`, `tolerations`, `annotations`, `labels`, `volumes`,
  `volume_mounts`, `shared_volumes`, `ready_timeout` (default `15m`). The Kubernetes objects use Kubernetes
  field names (`seccompProfile`, `runAsUser`, ...) and are checked against
  the API types.
- Defaults: the container drops all capabilities, cannot escalate
  privileges and uses the `RuntimeDefault` seccomp profile; the Pod runs as
  10001:10001 (the sandbox image's user) with `fsGroup` 10001. Unset (null)
  means these defaults; `{}` means none.
- `sessions.profiles.<name>.pod` overrides any of them except `namespace`,
  `kubeconfig` and `ready_timeout`: a string or object it sets replaces the
  default, while `node_selector`, `annotations` and `labels` are merged,
  and `shared_volumes` are merged by `name` (the profile's entry wins). A
  profile sets `image` or `pod.image`, not both.
- The Pod template is recorded when a session is created: changed settings
  reach a session once it is deleted and started again.

**Shared volumes.** `pod.shared_volumes` mounts existing
PersistentVolumeClaims, in `pod.namespace`, into every session's Pod; unlike
`volumes`/`volume_mounts`, a profile adds to them rather than replacing them.
Each entry has a `name` (the Pod volume's, a DNS label, not `sandbox`), a
`claim_name`, an absolute `mount_path` outside `/sandbox`, and optionally
`read_only` and `sub_path`. Names and mount paths must not clash with each
other or with `volumes`/`volume_mounts`. Sundae only mounts these claims; it
never creates or deletes them. A shared mise cache, a ReadWriteMany claim
mounted at `/mise` so tools are installed once for every session:

```yaml
pod:
  shared_volumes:
    - name: mise
      claim_name: mise-cache   # ReadWriteMany, e.g. CephFS or NFS
      mount_path: /mise
```

The image then points mise at it (`ENV MISE_DATA_DIR=/mise`, and
`MISE_CACHE_DIR=/mise/cache`). The Helm chart can create such a claim
(`podRuntime.sharedVolumes`, see its README).

**Shared logins.** A shared volume's `links` are symlinks Sundae makes in
the sandbox container at every session start and attach, so tool logins live
on one ReadWriteMany volume for all sessions. With the chart, for pi in the
Sundae sandbox image (`HOME=/sandbox`, pi's default directory
`~/.pi/agent`):

```yaml
podRuntime:
  sharedVolumes:
    - name: auth
      create: true
      storageClass: cephfs-rwx
      size: 1Gi
      accessModes: [ReadWriteMany]
      mountPath: /auth
      links:
        - { path: /sandbox/.pi/agent/auth.json, target: pi/auth.json }
        - { path: /sandbox/.pi/agent/mcp-auth.json, target: pi/mcp-auth.json }
```

(`pod.shared_volumes[].links` in the config file.) `path` is where the tool
in *your* image keeps the file: with the Sundae sandbox image `HOME` is
`/sandbox`; an image that sets `PI_CODING_AGENT_DIR` (e.g.
`/home/<user>/.config/pi`) uses that directory instead, and it must be
writable by the pod's UID. `path` is absolute, not `/`, and neither at or
under a mount (another shared volume, `volume_mounts`; `/sandbox` is fine)
nor at, under or above another link's `path`. `target` is relative to what
is mounted (after `sub_path`), without `..`; a volume with links needs a
`mount_path` without spaces, backslashes or control characters.

At each start and attach, for each link:

- The volume must be mounted in the session (a volume added after the
  session was created is not, until it is recreated); else it is skipped.
- A file already at `path` moves to the volume if the volume has none yet.
  If the volume has one, the volume's copy wins, whatever its age: the local
  file is kept as `<path>.sundae-bak.<time>.<pid>` with a warning. Two
  sessions migrating at once both keep their files: one lands on the volume,
  the other in a backup.
- A symlink elsewhere is replaced (and reported); a directory, or a file
  where the target is a directory, is left alone with a warning. A `path`
  that already is the target (through a linked parent directory) is left
  alone.
- New directories on the volume are mode 0700, and a failed link is a
  warning: the session still starts.

- Pod runtime only; not on a `read_only` volume.
- Links are made by exec, not in the Pod spec, so changing them recreates no
  Pod; a container restart without an attach loses them until the next
  attach.
- **The logins are shared with every session, of every user, that mounts
  the volume through that pod config or profile** (and so is a logout): all
  session pods run as the same UID, so the 0700 directories only keep other
  UIDs out. Sundae is single-user by design for now; give a profile its own
  volume (or `sub_path`) to keep its logins apart.
- The credentials are only on the volume, never in the image.

Sundae sets no workload-specific settings: what a workload needs (another
RuntimeClass, a relaxed seccomp profile, capabilities, a device volume) goes
into `pod:` or a profile's `pod:`, and what it needs in the image goes into
the image.

**Docker runtime.** Sundae talks to the engine at `docker.host`
(`unix:///path` or `tcp://host:port`, with `tls_ca`, `tls_cert` and
`tls_key` for TLS; empty: `$DOCKER_HOST`, else the default socket). Podman's
Docker-compatible API works too.

- The container runs the image with `/bin/sh` as its main process,
  `HOME=/sandbox`, restart policy `unless-stopped`, and the session's labels
  (`sundae.*`). `/sandbox` is a named volume of the same name as the
  container, which the engine fills from the image's `/sandbox` on first
  use. A missing image is pulled.
- `session suspend` stops the container: the session's program stops, the
  container and `/sandbox` stay. Start, attach and resume start it again and
  start the program again. `session delete` removes the container and the
  volume. A container that stopped by itself also shows as suspended.
- Settings: `image` (empty: `openshell.image`), `user` (empty: the image's),
  `network` (empty: the engine's default), `runtime` (the engine's OCI
  runtime, e.g. `runsc`), `volume_driver`, `volume_options`, `memory` and
  `cpus` (quantities: `4Gi`, `2` or `500m`), `cap_add`, `cap_drop` (default
  `[ALL]`), `security_opt` (default `[no-new-privileges:true]`), `devices`
  (`host-path[:container-path[:permissions]]`), `labels`, and
  `ready_timeout` (default `15m`). For the lists, unset (null) means the
  defaults and `[]` means none.
- `sessions.profiles.<name>.docker` overrides any of them except `host`,
  the TLS files and `ready_timeout`: a value it sets replaces the default,
  while `labels` and `volume_options` are merged.
- Sandboxes reach Sundae over `openshell.clone_url`, which must be
  reachable from the container's network.

A profile's runtime-specific settings sit under the runtime's name:
`sessions.profiles.<name>.openshell` holds `providers` and `runtime_class`,
and only a profile whose runtime is `openshell` may set it. The old keys
`sessions.profiles.<name>.providers` and `sessions.profiles.<name>.runtime_class`
are errors; `sundae config check` names where each one moved.

**Providers.** `sessions.profiles.<name>.openshell.providers` lists
[OpenShell providers](https://github.com/NVIDIA/OpenShell/blob/v0.1.8/docs/how-it-works/providers/overview.mdx)
to attach to the sandboxes of that profile's sessions, so a secret is
available only to sessions of the profiles that list its provider. Sessions
without a profile get none (there is no default list). Declare the
providers in `openshell.providers` and Sundae creates and updates them on the
gateway from credential files (see "Declared providers" below). A provider a
profile lists that is not declared is attached by name, as before: create it
on the gateway yourself, e.g.
`openshell provider create --name my-claude --type anthropic --from-existing`.
The gateway keeps the credentials: the sandbox only ever sees opaque
placeholders (`openshell:resolve:env:...`) in its environment variables
(`ANTHROPIC_API_KEY`, `GITHUB_TOKEN`, ...), which the sandbox proxy replaces
with the real value on requests to the provider's endpoints. Names are 1 to
253 bytes without spaces, commas or control characters, at most 32 per
profile; duplicates are dropped.

- A new session's sandbox is created with the profile's providers (recorded
  in its `sundae.providers` annotation). A provider that does not exist
  fails `session start` with an error naming it and the profile.
- On every `session start` and `session attach` of an existing session,
  Sundae makes the sandbox's providers match its profile's current list:
  it attaches the missing ones and detaches the others, including any
  attached by hand with `openshell sandbox provider attach`. A provider
  that does not exist fails the command; any other failure is a warning,
  and the session keeps the providers it has. A session whose profile is no
  longer configured keeps its providers.
- OpenShell gives a process the placeholders of the providers attached when
  it starts, and never changes a running process's environment. A running
  program keeps its credentials after an attach changes the providers
  (exit it and attach again to restart it with the new set); a detached
  provider's placeholders stop resolving at once. A sandbox applies a
  change within its policy poll interval (10 seconds by default), so a
  program started within that time of an attach may miss the new
  provider: start it again.
- osewa starts a session's program with a clean environment, so Sundae
  hands every session's program the environment
  OpenShell gives exec'd commands: on creating the osewa session it writes
  that environment (the provider placeholders and settings, the
  `SSL_CERT_FILE`-style CA variables of the sandbox proxy, `SANDBOX`),
  less `HOME`, `USER`, `LOGNAME`, `SHELL`, `PATH`, `TERM` and osewa's and
  Sundae's own settings, to `/tmp/sundae/session-env.<pid>` (mode 0600,
  outside `/sandbox` and so off the session's storage); the session's login shell
  exports it and deletes the file before it starts the program, which
  passes it on to everything it runs (`bash -l` included). The file holds
  placeholders, never credentials. Sessions without providers need it
  too: the sandbox proxy terminates TLS for every sandbox, so programs such
  as npm must trust its CA.
- `session ls --json` lists each session's attached `providers`.

**Sandbox runtimes.** By default a sandbox pod runs with the cluster's
default container runtime (runc). To run the sandboxes of a profile with
another runtime, for example [Kata Containers](https://katacontainers.io/),
set `sessions.profiles.<name>.openshell.runtime_class` to the name of a Kubernetes
`RuntimeClass`, for example `kata-containers`. `openshell.runtime_class`
sets the runtime for sessions whose profile sets none, and for sessions
without a profile. The value `default` in a profile selects the default
runtime, also when `openshell.runtime_class` is set.

- Kata runs under OpenShell, not next to it. Sundae sends the name as the
  sandbox template's `runtime_class_name`, and OpenShell's Kubernetes
  driver sets it as `runtimeClassName` on the sandbox pod. This typed field
  has precedence over the driver's `default_runtime_class_name`. It does
  not need `allow_driver_config` in the gateway's `gateway.toml`.
- Only the sandbox (workload) pod gets the runtime. The OpenShell supervisor
  pod uses the driver's `supervisor_runtime_class_name`, which is gateway
  configuration.
- The cluster must provide the runtime: install it on the nodes (for Kata,
  for example with kata-deploy) and create the `RuntimeClass`. Sundae does
  not check that the `RuntimeClass` exists. If it does not exist,
  Kubernetes does not create the sandbox pod, and `session start` fails
  with an error or after `openshell.ready_timeout`.
- The runtime must let the OpenShell sandbox apply Landlock and its nested
  seccomp filter. OpenShell fails closed: when the runtime blocks these
  operations, the sandbox does not start. Do not add capabilities or an
  unconfined seccomp profile to make a runtime work.
- Kata does not make podman (or any nested container runtime) work in an
  OpenShell sandbox. OpenShell's own seccomp filter, applied inside the
  sandbox whatever the runtime, blocks `mount`, `setns`, `clone3`, and
  `unshare`/`clone` with `CLONE_NEWUSER`, and sets `no_new_privs`; OpenShell
  0.1.8 has no setting to relax it. Nested containers need the `pod`
  runtime, where the pod's security settings are yours to choose.
- A sandbox keeps the runtime it was created with, the same as its image.
  A change to `runtime_class` applies to new sessions only. Sundae records
  the runtime in the sandbox's `sundae.runtime-class` annotation.
- The TUI's new-session form shows each profile's runtime next to its
  image and command.

**Declared providers.** Each `openshell.providers` entry is a provider
Sundae creates on the gateway and keeps up to date, so credentials come from
Kubernetes Secrets (synced e.g. by External Secrets) instead of a manual
`openshell provider create`:

- `name` is the provider's name, which profiles list; `type` its provider
  profile ID (`anthropic`, `github`, an imported profile; `openshell profile
  list`); unique names, same rules as above. `type` cannot change once the
  provider exists: OpenShell refuses, and Sundae reports it until you delete
  the provider (`openshell provider delete`) so it is created again.
- `credentials_dir` is a directory with one file per credential: the file
  name is the credential key, an environment variable name such as
  `GITHUB_TOKEN` (not `v<digits>_...`, which OpenShell reserves), and its
  content the value, less one trailing newline; at most 32 files of at most
  8192 bytes. A Secret mounted as a volume is such a directory (its `..data`
  link and `..<timestamp>` directory are skipped, links are followed). Omit
  it only for a provider type that needs no credentials (`pypi`).
- `config` is the provider's non-secret settings (`ANTHROPIC_BASE_URL: ...`),
  one-line values; keys starting with `sundae.` are reserved.
- `adopt: true` lets Sundae take over a provider of that name that it did not
  create (see below).

When OpenShell is enabled, the server and `sundae config check` read every
`credentials_dir` at startup: a missing, empty or malformed one is a config
error naming the provider and file, never a value. The server then syncs the
declared providers at startup and every `openshell.providers_sync` (default
`1m`, at least `10s`), reading the files again each time:

- A missing provider is created with the label `sundae.managed=true`.
- A provider is updated only when its type, credentials or config changed.
  Sundae keeps its sync state in three provider config entries:
  `sundae.sync-hash` (an HMAC-SHA256 of the type, credentials and config,
  keyed with a secret Sundae keeps in `<data>/openshell/provider-sync.key`,
  so the hash says nothing about the credentials), and
  `sundae.credential-keys` and `sundae.config-keys` (the keys it set, so a
  key removed from the directory or `config` is deleted: OpenShell merges an
  update into the stored provider). OpenShell 0.1.8 sets labels only on
  creation and never returns credentials, which is why the state is kept
  in config. A change made out of band with `openshell provider update`
  is not noticed until the files or config change.
- An existing provider without the managed label (created by hand) is left
  alone and reported as a `conflict`: delete it to let Sundae create it, or
  set `adopt: true` to have Sundae update it in place (it keeps its labels
  and any credential keys Sundae did not set).
- A provider Sundae created that is no longer declared is kept and listed as
  `undeclared`; with `openshell.prune_providers: true` Sundae deletes it.
  OpenShell refuses to delete a provider attached to a sandbox; Sundae tries
  again every sync.
- Each provider is synced on its own: one failing does not hold up the
  others or the server. `session start` of a profile that lists a declared
  provider whose last sync failed fails with an error naming it;
  `session attach` warns and goes ahead.
- Outcomes are logged (names and credential keys only), published as
  `openshell.provider` events (created, updated, deleted, and failed when
  the error changes) and counted in `sundae_openshell_provider_syncs_total`
  (`provider`, `result`); `sundae_openshell_provider_sync_ok` is 1 while a
  provider's last sync succeeded.

`ssh <host> openshell providers` (admins only; `--json`) lists the declared
providers with their state, owner (`sundae`, `adopted`, `other` for a
conflict), last sync and error, credential key names (never values) and
the profiles that list them, then the undeclared ones Sundae created, then
the `manual` ones profiles list without declaring them.

**Rotation.** A new value in the Secret reaches the mounted files (after the
kubelet's sync delay, typically a minute or two) and the gateway on the
next sync, as an update of the same provider. What the sandboxes do with it
is OpenShell's: a running sandbox notices the change within its poll
interval, and only processes started after that get references to the new
value. A running session program keeps the placeholders it started with: by
default they are revision-scoped, so they keep resolving the previous value
while OpenShell retains that revision and may then fall back to the current
one; a provider profile credential with `stable_placeholder: true` keeps one
placeholder across value-only updates, so a running program uses the new
value once the sandbox has installed it
([Profiles, Runtime Limitations](https://github.com/NVIDIA/OpenShell/blob/v0.1.8/docs/how-it-works/providers/profiles.mdx)).
To be sure a session uses a rotated credential, exit its program and attach
again (or `session delete` and start it). Deleting and recreating a provider
(a type change) gives it new placeholders; Sundae never does that itself.

A placeholder only resolves when the sandbox's network policy lets the
calling binary reach the endpoint, the endpoint is in the provider's
credential binding, and the credential is in the declared place (the
`Authorization` header by default); see "How Credential Injection Works" in
the providers overview. The policy Sundae gives sandboxes (see "Sandbox
egress") allows only its own endpoints and `openshell.network_policies`,
and binds no credentials. What the operator must provide:

- **Provider profiles.** A provider's type is an imported provider profile
  (`openshell profile import`); its `endpoints` bind the credential and its
  `binaries` must be the paths of the client programs in your sandbox image
  (`/usr/bin/curl`, `/usr/local/bin/claude`, ...). A profile whose binaries
  do not match the image has its credential withheld and its traffic denied
  ([Profiles](https://github.com/NVIDIA/OpenShell/blob/v0.1.8/docs/how-it-works/providers/profiles.mdx)).
  Attached providers add their profile's `_provider_*` network policy
  entries to the sandbox's effective policy, so a profile that covers its
  endpoints and binaries needs no policy of yours.
- **Endpoints outside a profile.** Any endpoint the agent reaches that the
  provider policy does not allow needs an `openshell.network_policies`
  rule (see "Sandbox egress"). An endpointless profile binds only through a
  sandbox policy endpoint naming the provider instance
  (`credential_binding: {provider: my-api}`), which those rules cannot
  express: that needs your own policy (`openshell.sandbox_policy: image`).
- **HTTPS inspection.** The proxy substitutes credentials only in traffic
  it handles as HTTP: an endpoint with `tls: skip` or a raw tunnel never
  resolves a placeholder. The programs must trust the sandbox proxy's CA,
  which the forwarded `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`,
  `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE` and `GIT_SSL_CAINFO` point at.

**Git identity.** A sandbox has no git or jj identity of its own, so
without one the first `git commit` fails and jj commits have no author.
Sundae can set one per repository:

1. a repository imported from a forge (see [Forges](#forges)) uses that
   forge's `forges[].git_identity`, e.g. the account's noreply address;
2. any other repository, and one whose forge has no `git_identity`, uses
   `sessions.git_identity`;
3. with neither, Sundae sets nothing, as before.

The forge link comes from the repository's git config (`[forge] name`), so
it follows the repository, not the user. On every `session start` and
`session attach` the identity is written into the checkout's own repository
config: `git -C /sandbox/<repo> config user.name/user.email` (`.git/config`),
and for jj and colocated repositories `jj config set --repo` (jj's
per-repository config). The sandbox user's `~/.gitconfig` and jj user config
are never touched, so an identity set there by hand still applies to other
checkouts. The first clone already uses it (`jj git clone --config
user.name=... --config user.email=...`, `git clone -c ...`), so jj's initial
working-copy commit has the right author. A checkout that is missing or not
a repository is left alone; a failure to set the identity is a warning, not
a failed start. A changed identity reaches existing sessions on their next
start or attach and applies to commits made from then on; jj leaves the
author of the current working-copy commit as it is (`jj metaedit
--update-author` changes it). Removing an identity from the config leaves the
one already written in existing checkouts.

jj keeps its per-repository config outside the checkout, under
`$XDG_CONFIG_HOME/jj/repos/` (`~/.config/jj/repos/` without
`XDG_CONFIG_HOME`). Sundae's setup commands run without a login shell, so
on every start and attach Sundae first runs one login shell (`sh -l`), reads
its `XDG_CONFIG_HOME`, and gives that value to the clone and to the commands
that write the identity and the forge remotes' jj config. An image whose
login files set `XDG_CONFIG_HOME` then gets the config where its shells read
it. Nothing else is taken from the login shell. A login shell that fails is
a warning, and Sundae writes to jj's default directory, as before.

Both settings are server-wide, like the forge tokens: every user's sessions
of a repository commit as the same identity. `name` and `email` are both
required when the block is set; the email must look like `user@host`;
neither may contain control characters or `<`/`>`, and each is at most 256
bytes. `sundae config check` reports a problem naming the key, e.g.
`forges[0] (github): git_identity.email is required when git_identity is set`.

**osewa in the sandbox.** Sundae pins one osewa release (its protocol is a
draft). On every start and attach it:

1. uses `osewa` from the image's `PATH` if it is the pinned version, else
   uploads the pinned Linux build from `sessions.osewa.binary_dir` (checked
   against the release's SHA-256 here and again in the sandbox) to
   `/sandbox/.local/lib/sundae/`. The Sundae image built from
   `Containerfile` carries both builds; the sandbox image from
   `deploy/sandbox/Containerfile` has osewa already. The OpenShell Go SDK has
   no file transport yet, so the upload goes through exec calls, about 55 of
   them; it happens once per sandbox.
2. starts `osewa server` on `127.0.0.1:<port>`, loopback only, with QUIC and
   port forwarding off, unless it is running. It runs detached from the exec
   that started it, until the sandbox stops.
3. once per sandbox, gives the bridge an osewa client identity
   (`~/.config/sundae/osewa-client`) and enrols it with that server.
4. starts the session's program in an osewa session in `/sandbox/<repo>`
   through `/bin/sh -l`, unless the one recorded in
   `~/.config/sundae/osewa-session` is running.

The bridge is `osewa attach` against that loopback server. Sandbox images
other than the one in `deploy/sandbox` need `sh`, `git`, `gzip`, `base64`
and `sha256sum` (and `flock`, used when present). osewa ends a session that
has had nobody attached and no output for 24 hours.

**Session status.** Agents report what they are doing with the
[Program Status Protocol (OSC 7501)](https://www.superlogical.com/rex/docs/build/program-status);
osewa keeps each session's latest report. While sessions are on, Sundae
reads it from every running session, in every runtime: every `sessions.status.poll_interval`
(default 10s) it lists the sandboxes it created and, in each Ready one, runs
`osewa local ls` (one exec per sandbox, at most 8 at a time, each cut off
after 15 seconds) and finds the session's program by the id recorded in the
sandbox. It keeps, in memory only, the state, kind, progress, program, title
and message, how many clients are attached, how long osewa has seen no
output, whether the program exited and with what status, when the state last
changed, and when and why the last poll failed. Each change goes on the event
bus as a status event (so `notifications` see it), and a program exiting as
an `exited` lifecycle event. The first poll after Sundae starts only
records what it finds, so a restart does not notify again about every
session; "last changed" then counts from the restart.

`session ls` shows it, most urgent first: blocked, error, done, working,
idle, then sessions that never reported:

```
Repository  Name    Phase      State                           Message                   Attached  Changed
infra       claude  Suspended  ▲ blocked · permission · suspended  Apply 3 to add, 1 to cha…  0         4m
sundae  main    Ready      ● working 40%                   Running go test ./pkg/…   1         now
dotfiles    main    Ready      · none                          -                         0         3h
```

(Profile and Sandbox columns left out.) The message is the agent's `msg`,
else its title, else the program's name, with control and invisible
formatting characters removed and cut to 60 characters. After the state come
the blocked kind and progress, then `suspended` or `starting` for the sandbox,
`exited` when the program has ended, and `stale` when the last poll failed: a
session that cannot be read keeps its last known status. Suspended,
stopped and starting sandboxes are never exec'd; a suspended session shows
the status it had when it was suspended. `session ls --json` prints the same
as a list of objects (`state` is `none` when there is no report, `suspended`
is true for a suspended session); text from the agent is sanitised there
too, but not cut. Listing never resumes a suspended session. osewa keeps
only the root record, so child records (`id=...`) and
changes between two polls are not seen.

**Signals.** `session signals` shows the history behind `session ls`: every
status change and lifecycle step (`created`, `resumed`, `ready`,
`suspended`, `exited`, `deleted`, `failed`) of your sessions that went on the event bus,
newest first. Forge results are not signals.

```
TIME      STATE                   SESSION                       MESSAGE
14:02:11  ▲ blocked · permission  infra / claude-1              Apply 3 to add, 1 to change?
14:02:03  ● working               infra / claude-1              Planning
13:58:40  ✓ done                  sundae / forge-sync       Implemented GitHub discovery
13:12:00  ○ idle · suspended      dotfiles / main               suspended while idle; storage kept
12:50:19  + created               sundae / tui              sandbox created
```

A status row has the state's glyph and word, its progress and blocked kind,
and the message as in `session ls` (sanitised; with a PTY, `ssh -t`, each row
is cut to the terminal's width, otherwise not cut). A child record would show
its id after the session name (`sundae / tui/lint`). A lifecycle row
shows the session's last known state with the step after it (`○ idle ·
suspended`), except `+ created`, `- deleted` and `✗ failed · start`, whose message
is the reason. Times are the server's; rows older than today show the date.

`--repo R` and `--name N` select sessions, `--attention` only what asks for
you (blocked, error and done reports, and failures), and `--limit K` the
newest K (default 50, `0` for all kept). `--json` prints one JSON object per
line, with the agent's text sanitised but not cut. `--follow` (no `-t`
needed) first prints the signals kept, oldest first like `tail -f`, then each
new one as it arrives, until you disconnect (Ctrl-C) or the server shuts
down. You only ever see your own sessions.

The limits: signals are kept in memory only, the last `sessions.signals.keep`
(default 1000) across all users, so the feed is empty after a restart and a
busy user can push out another's older signals. They come from polling, so a
state that lasts less than `sessions.status.poll_interval` may never show,
and child records never do; the first poll after a restart records what it
finds without a signal. A complete feed needs an in-pod watcher that pushes
every report (roadmap item C4), which is not built yet. If Sundae falls
behind the event bus, a `! missed` row (JSON `"type": "gap"`) marks where
events were lost, rather than leaving a silent hole; so does a `--follow`
reader that fell further behind than the feed keeps.

**Suspending idle sessions.** A session nobody uses is suspended: its
sandbox is stopped and its storage kept (the pod runtime deletes the Pod, the
docker runtime stops the container, OpenShell suspends the sandbox, keeping
its memory where the compute driver can), so it uses no CPU until someone
comes back. A session is suspended once, for the whole of
`sessions.suspend.after` (default 30m), nobody has been attached (osewa
counts no attached client, and Sundae has no bridge open on it) and it has
not reported `working`. Every other state counts as not working, so an agent
waiting on you (`blocked`) is suspended too and still reads `▲ blocked ·
suspended`. A program that never reports a status must also have been quiet
that long (osewa has seen no output from it), so a plain shell running a
long build is not stopped. A program that has exited runs nothing, so its
session is suspended like an idle one; the next attach starts it again
either way. Sundae also counts its own bridges: from the moment `session
start` or `session attach` begins preparing a session until its bridge
closes, however it closes, the session is not suspended. The idle window
starts again whenever Sundae sees a client attached, a bridge open or close,
a `working` report, or the sandbox come back up, and when Sundae starts.
Each suspend is a `suspended` lifecycle event (`op` `auto`, or `suspend` for
`session suspend`).

`session start`, `session attach` and `session resume` resume a suspended
session (and say so), then carry on as usual; that is a `resumed` event. An
OpenShell resume asks the gateway to boot the sandbox cleanly if its memory cannot be
restored (`RestartIfRestoreFails`): the session stays usable with what the
backend kept of `/sandbox`, rather than failing until it is deleted. osewa's
server and the program are gone after such a restart, and after any pod or
docker suspend, so Sundae starts them again, as for an exited program, and
tells you: `Started claude again: it was not running when the session
resumed (it had exited, or the sandbox could not restore its memory and
restarted cleanly)`. Whatever the program held in memory, such as an
agent's conversation, is lost then.

`session suspend` suspends a session at once (not while a bridge is open on
it); `session resume` resumes one without attaching. Sundae only suspends
sandboxes it created (labelled `sundae.managed=true`, with an owner and a
repository). An OpenShell sandbox needs a compute driver with OpenShell's
suspend-resume capability; the OpenShell 0.1.8 Kubernetes driver has none.
When the gateway refuses, `session suspend` fails saying so (the session
keeps running; `session delete` removes it), and the idle suspend logs it
once, stops trying for that sandbox until Sundae restarts, and `session ls
--json` shows why under `unsuspendable`. Set `sessions.suspend.enabled:
false` to not suspend idle sessions at all. After a Sundae restart a session
that was suspended before shows no status until it is resumed: the status is
kept in memory only.

**Removed: S3 snapshots.** Earlier releases could save `/sandbox` to S3 and
restore it. That is gone, with `session snapshot`, `session start --restore`
and `--fresh`, and `session end --force` and `--delete-snapshot`. A config
that still has `snapshots`, `sessions.suspend.fallback` or a
`SUNDAE_SNAPSHOTS_*`/`SUNDAE_SESSIONS_SUSPEND_FALLBACK` variable fails
`sundae config check` and startup, naming the setting; delete it.

**Client TLS secret.** In Kubernetes, mount the gateway's client certificate
secret, typically `openshell-client-tls`, into the Sundae pod and point the
`tls_*` settings at it:

```yaml
volumes:
  - name: openshell-tls
    secret:
      secretName: openshell-client-tls
containers:
  - name: sundae
    volumeMounts:
      - name: openshell-tls
        mountPath: /etc/openshell-tls
        readOnly: true
```

**Git credentials.** On each `session start` and `session attach`, Sundae
issues a short-lived access token named `openshell:<sandbox>` (see
`token_ttl`) and prunes expired ones of that name. It writes the token, as an
`http.<clone_url>/.extraHeader` basic-auth header, to
`/tmp/sundae/gitconfig` in the sandbox (mode 0600, in a 0700 directory),
and adds that file to the sandbox user's `~/.gitconfig` as an
`include.path`. So every git process in the sandbox, including agents in osewa
sessions, which start with a clean environment, uses the newest token. The
token is never in `.git/config`, `~/.gitconfig`, anything under `/sandbox`
(so never on the session's storage), a command line Sundae builds, or the
sandbox's spec. In the OpenShell runtime it reaches the sandbox in the
environment of the exec that writes the file; the pod and docker runtimes
send it on that exec's standard input, so it is not in the pod exec request
(and the API server's audit log) or the exec's environment. It grants your
read/write access, so agents can push. Processes inside the sandbox can
read it. `session delete` revokes it.

**Forge-linked repositories.** A repository imported from a forge (see
[Forges](#forges)) whose forge is still configured is cloned with jj, and
its checkout gets two remotes:

| Remote | Fetch | Push |
|---|---|---|
| `sundae` | the Sundae replica | the Sundae replica (the default) |
| `origin` | the forge repository, over HTTPS | refused: `pushurl` is `file:///sundae-forwards-pushes/use-jj-git-push-to-sundae` |

and repository jj config `git.push = "sundae"`, `git.fetch = ["sundae",
"origin"]` and `remotes.sundae.auto-track-bookmarks = "*"`. `jj git fetch`
fails as a whole when one remote fails, so a session without the forge's
token (its `token_file` unset or unreadable) gets `git.fetch = ["sundae"]`
instead, with a warning; the next start or attach with the token adds
`origin` back. `origin` is the
forge's web URL plus `<path>.git`, even when the server syncs over
`ssh_key_file`. Sundae sets the remotes and the config on every `session
start` and `session attach`, so a checkout cloned earlier (whose `origin`
was Sundae) is fixed up: its `origin` is renamed `sundae` (jj moves its
bookmarks and `trunk()` along) and a new `origin` is added. A failure is a
warning, not a failed start. Repositories without a forge link are cloned
as before.

The session also gets the forge's token, read again from `token_file` on
every start and attach, for each forge of the session's repositories and no
other:

- in `/tmp/sundae/gitconfig`, an `http.<forge url>/.extraHeader` basic-auth
  header (`x-access-token:<token>` for GitHub, `oauth2:<token>` for
  GitLab), so `jj git fetch` and `git fetch origin` work;
- in `/tmp/sundae/forge-env` (mode 0600), which the session's shell sources
  before it starts the program: `GH_TOKEN` for github.com (plus `GH_HOST`
  for `*.ghe.com`), `GH_ENTERPRISE_TOKEN` and `GH_HOST` for GitHub
  Enterprise Server, `GITLAB_TOKEN` and `GITLAB_HOST` for GitLab. Two
  forges that need the same variable or URL: the first repository's wins,
  with a warning.

They travel like the Sundae token above: never in an argument, the
sandbox's or pod's spec, `/sandbox`, or the logs. In the OpenShell runtime
the real forge token (not an OpenShell provider placeholder) is in the
environment of the exec that writes the two files, base64-encoded, as the
Sundae token is; the pod and docker runtimes send it on standard input. Either
way processes in the sandbox can read it from the files. A running program keeps
the `GH_TOKEN` it started with; git reads the renewed file. The token can
push to the forge directly, outside Sundae's forward rules: that is an
accepted risk, and branch protection on the forge is the hard guard.

Sessions need egress to the forge: OpenShell sandboxes get a
`sundae_forge_<name>` rule (see "Sandbox egress"). Pod sessions need
`podRuntime.networkPolicy.allowForgeEgress` (TCP 443 to any address but the
private, link-local and loopback ranges of
`podRuntime.networkPolicy.forgeEgressExcept`) or an `extraEgress` rule when
the chart's NetworkPolicy is enabled; without either, `jj git fetch` fails
because `origin` is unreachable. The sandbox image (`deploy/sandbox/Containerfile`)
ships `gh` and `glab`.

Agent hint, for your `AGENTS.md` or prompt: push with `jj git push` (it
goes to `sundae`, which forwards to the forge); open a pull request with
`gh pr create --head <bookmark>` (or `glab mr create --source-branch
<bookmark>`), because jj leaves `HEAD` detached; see the forge's state with
`jj git fetch` and `<bookmark>@origin`.

A program left running longer than `token_ttl` after the last start or
attach loses git access until the next one renews the file. Attach again, or
raise `token_ttl` for long-running agents.

**Private paths.** Files a forge-linked repository needs in sessions but the
forge must never receive (e.g. `AGENTS.md`, `_bmad/`, `.claude/`) are its
private paths: the forge's `private_paths`, or the repository's own list,
which replaces it:

```sh
ssh -p 23231 localhost repo private-paths gh/me/tool                       # the effective list and its source (repo or forge)
ssh -p 23231 localhost repo private-paths gh/me/tool AGENTS.md _bmad/      # replace the repository's list (write access)
ssh -p 23231 localhost repo private-paths gh/me/tool --clear               # back to the forge's private_paths
```

The repository's list is kept in its git config (`sundae.privatepath`,
multi-valued); paths are relative, without `..`, and not inside `.git` or
`.jj`. The command refuses repositories without a forge link. Sundae keeps
the files on `refs/sundae/private` in its repository: one commit chain
built with git plumbing (a temporary index, `write-tree`, `commit-tree`), so
no branch ever contains them, `jj git fetch` and `jj git push` ignore the ref,
and the forward never sends it.

- **Restore**, on every `session start` and `session attach`: each path is
  added to `.git/info/exclude` as `/<path>` (so `jj status` and `git status`
  do not show the files), `refs/sundae/private` is fetched from `sundae`
  (into the checkout's `refs/sundae/private-remote`), and files missing from
  the work tree are checked out of it. A file that exists is never
  overwritten: local edits win. The checkout records in
  `refs/sundae/private-base` the version of each file it last synced: the
  fetched one where the work tree matches it, else the one it had.
- **Save**, on `session suspend` (also the idle suspend), `session delete`
  and `session save-private`: only the files this checkout added, changed or
  deleted since `refs/sundae/private-base` are sent. They are applied to the
  ref's current tip (fetched first) and committed on top of it, as the
  session's git identity, else `Sundae <sundae@localhost>`, and pushed to
  `sundae` without force. Nothing changed: no commit, no push. So an
  unedited file, even an older copy, never replaces another session's newer
  save, and two sessions editing different files both keep their edits. If
  another session saved meanwhile, the push is redone once on the new tip;
  for the files both changed, the later save wins, and the previous content
  stays in the ref's history. Nothing is saved while no files exist and none
  were synced before.
- A path the repository tracks (in `HEAD`) is skipped with a warning, both
  ways; a forwarded push that adds an untracked private path is refused.
- A failed save on suspend is a warning: the session's storage keeps the
  files. On delete it refuses the delete and nothing is lost; retry with
  `session save-private`, or `session delete --discard-private` to delete
  anyway. A session that is not running cannot save, and its suspend's save
  may have failed, so deleting one with private paths is refused too: resume
  it and run `session save-private`, or pass `--discard-private`.

**Sandbox egress.** OpenShell denies a sandbox all network access its
policy does not allow, and git (and jj, which runs git) in the sandbox must
reach Sundae's internal HTTP endpoint. With `openshell.sandbox_policy:
sundae`, the default, Sundae gives every sandbox it creates a policy that
allows it: OpenShell's restrictive default policy (`/sandbox` and `/tmp`
writable, the system directories read-only, the default process identity;
`restrictive_default_policy()` in OpenShell 0.1.8) with these network rules,
each inspecting nothing:

- `sundae_git`: the host and port of `openshell.clone_url` (or
  `http.public_url`), 80 or 443 by scheme when the URL has no port, for any
  program;
- `sundae_forge_<name>`, one per forge: the forge's web host and port, plus
  `api.github.com` for github.com (`api.<host>` for `*.ghe.com`), for
  `/usr/bin/git`, git's `git-remote-https` (`/usr/libexec/git-core` or
  `/usr/lib/git-core`), `/usr/bin/jj`, `/usr/bin/gh` and `/usr/bin/glab`
  only. Other forge endpoints (artifact downloads, for example) go in
  `openshell.network_policies`. A sandbox keeps the policy it was created
  with, so a forge added later reaches existing sessions only once they get
  a new sandbox;
- the rules in `openshell.network_policies`.

Providers attached to a sandbox add their profiles' rules on the gateway.
Anything else a session needs, such as an agent's API that no provider
covers or a package registry, goes in `openshell.network_policies`:

```yaml
openshell:
  network_policies:
    - name: anthropic
      endpoints:
        - host: api.anthropic.com       # a name, an IP, or *.example.com
          port: 443                     # or ports: [80, 443]
      binaries: [/usr/local/bin/claude] # empty: any program
    - name: pypi
      endpoints:
        - host: pypi.org
          port: 443
          protocol: rest                # inspect requests...
          access: read-only             # ...and allow only reads
        - host: files.pythonhosted.org
          port: 443
    - name: npm
      endpoints:
        - host: registry.npmjs.org
          port: 443
          protocol: rest
          access: full
          allow_encoded_slash: true     # scoped packages: /@scope%2fname
```

An endpoint needs a `host` or `allowed_ips` (IP addresses or CIDR ranges
every resolved address must be in; a wildcard host needs them to reach a
private address, an exact name does not), and `port` or `ports`. `protocol`
is empty (connections pass through the sandbox proxy uninspected, right for
git, curl and most clients), `rest` (with `access`: `read-only`,
`read-write` or `full`) or `tcp` (native TCP, for non-HTTP clients).
OpenShell still parses HTTP on a default endpoint and rejects a path with an
encoded slash (`%2F`), as npm sends for scoped packages: such an endpoint
needs `protocol: rest` and `allow_encoded_slash: true`. Names
may not start with `sundae_`. The environment form is
`SUNDAE_OPENSHELL_NETWORK_POLICIES_<i>_NAME`, `..._BINARIES` (comma-separated)
and `SUNDAE_OPENSHELL_NETWORK_POLICIES_<i>_ENDPOINTS_<j>_HOST`, `_PORT`,
`_PORTS`, `_PROTOCOL`, `_ACCESS`, `_ALLOWED_IPS`, `_ALLOW_ENCODED_SLASH`. `sundae config check`
checks the rules; the gateway checks the whole policy again when it creates
a sandbox.

The policy is sent only when a sandbox is created, and takes precedence over
the image's `/etc/openshell/policy.yaml`. An existing sandbox keeps the
policy it was created with, through stops, suspends and resumes; a change
reaches a session when it gets a new sandbox (`session delete`, then start it
again). A gateway-global policy (`openshell policy set --global`) replaces
every sandbox's policy, Sundae's included.

To ship your own policy in the image instead, set `openshell.sandbox_policy:
image`: Sundae sends none, and the image's `/etc/openshell/policy.yaml`
applies, or OpenShell's default, which allows no network access.
`network_policies` is then refused. That policy needs at least:

```yaml
network_policies:
  sundae_git:
    name: sundae_git
    endpoints:
      - host: sundae-http.sundae.svc.cluster.local
        port: 23232
    binaries:
      - path: "/**"
```

osewa needs no egress: the bridge reaches its server over loopback, and Sundae
turns its update checks off.

**Idle timeout.** A bridged session is an ordinary SSH session, so
`ssh.idle_timeout` (default 600 seconds) still applies. Terminal traffic in
either direction counts as activity. A connection that sits completely quiet
for longer than the timeout is disconnected; the program keeps running, and
`session attach` re-attaches. To avoid the disconnects, raise `idle_timeout`
or set `0`, or set `ServerAliveInterval` in your SSH client.

#### Notifications

Sundae can push a notification to your phone when an agent session needs
you or has finished, through [ntfy](https://ntfy.sh): the public ntfy.sh
server or a self-hosted one. It is off by default.

```yaml
notifications:
  # What notifies (quote the key; see below).
  "on": [blocked, done, error]
  # Per-session rate limit. "0s" sends every change at once.
  debounce: 30s
  ntfy:
    enabled: true
    # The server's base URL, without the topic.
    url: https://ntfy.sh
    # 1 to 64 letters, digits, '-' or '_'.
    topic: my-unguessable-topic
    # Optional access token (tk_...), sent as a bearer token. The file is
    # read again for every message, so a rotated token needs no restart.
    token_file: /etc/sundae/secrets/ntfy-token
    # Optional URL opened when the notification is tapped.
    click_url: "https://git.example.com/{repo}?session={session}"
```

**What notifies.** `on` lists the triggers:

| Trigger | When | Priority |
|---------|------|----------|
| `blocked` | An agent waits for you: permission, a question, or a login (OSC 7501 `blocked`) | high |
| `done` | An agent finished a piece of work | default |
| `error` | An agent failed and stopped | default |
| `working`, `idle` | An agent started working, or came to rest. Off by default: noise on a phone | low |
| `session_failed` | Starting or ending a session failed, with the reason. Opt-in | default |
| `forge_failed` | A forge import, sync, push or listing failed. Opt-in. A repeat of the same failure (a scheduled sync failing every 10 minutes on an expired token) notifies once, and again only after a success | default |

The default is `[blocked, done, error]`. Agent states come from the
[Program Status Protocol (OSC 7501)](https://www.superlogical.com/rex/docs/build/program-status)
that agents report, as Sundae polls them (see "Session status" under
"Agent Sessions"): a change is seen up to `sessions.status.poll_interval`
late, and a state that lasts less than that may not be seen at all.

**What a notification says.** The title has the state's glyph, the state and
the session, for example `▲ blocked · infra / claude-1`. Each record of a
session (`id`) is told apart: a child record shows as `infra / claude-1/build`.
The body is the agent's message, led by what a blocked agent waits for
(`Needs permission: Apply 3 to add?`), then the program (`app`) and progress
when reported. Tags carry the state, kind and app. Everything an agent writes
is untrusted: control characters and invisible formatting characters are
removed, the title is capped at 192 bytes and the body at 1 KB, and Markdown
is never enabled.

**Rate limit.** Per session record, the first notification goes out at once
and opens a `debounce` window. Changes inside the window are held and only the
latest is sent when it closes, unless it repeats what was already sent (same
state, kind and message) or is a state that does not notify. So a flapping
agent sends at most one notification per window, the final state is never
dropped (it is sent when the window closes, or at shutdown), and an agent
that was blocked and then lost its status (it exited, or the shell prompt
returned) is not reported as blocked again.

**Tap action.** `click_url` may use `{repo}`, `{session}`, `{sandbox}` and
`{user}`, replaced with URL-escaped values (`/` in a repository name is kept).
A notification without a value for a placeholder it uses, such as `{session}`
on a forge notification, is sent without the tap action. Any scheme ntfy
supports works, such as `https://` or an app's own scheme.

**Delivery.** Messages are posted as JSON to the server's root URL. A request
times out after 10 seconds. Network errors, timeouts, `429` and `5xx` are
retried with exponential backoff (from 1 second, honouring `Retry-After`) for
up to 2 minutes; other responses, such as `401`, are not retried. Redirects
are not followed. Sending happens off the event bus, so a slow or unreachable
ntfy server never holds up sessions; if it stays down long enough for 64
messages to queue, further messages are dropped and counted in
`sundae_notifications_total{result="dropped"}`.

**Checks.** While `ntfy.enabled` is false nothing in this section is checked
beyond its types. When it is true, `url` and `topic` are required, `url` must
be an `http(s)` base URL without credentials or the topic, every `on` entry
must be a trigger, `debounce` must not be negative, `click_url` may only use
the placeholders above, and `token_file` must be readable and not empty (a
relative path resolves against the data path). There is no inline `token`
key. `sundae config check` reports all of it.

**YAML 1.1 tools.** Quote the `on` key (`"on":`). Sundae reads a bare
`on:` correctly, but YAML 1.1 tools such as Helm read it as the boolean
`true`; Sundae then reports `unknown key notifications.true` with a hint,
and the Helm chart refuses to render.

**Topic privacy.** On a public server anyone who knows a topic can read and
publish to it. Use an unguessable topic name, or an access-controlled topic
with an access token in `token_file`. The topic itself is in the config file.

Each setting has a `SUNDAE_NOTIFICATIONS_*` environment variable, for
example `SUNDAE_NOTIFICATIONS_ON=blocked,done` or
`SUNDAE_NOTIFICATIONS_NTFY_TOKEN_FILE=...`.

**Event bus.** Notifications are one subscriber of an in-process event bus
that carries session status changes, session lifecycle steps (created,
resumed, ready, suspended, exited, deleted, failed, each naming the repository,
session name and sandbox) and forge outcomes. Each subscriber
has a bounded buffer; one that falls behind loses events rather than slowing
anything down, counted in `sundae_events_dropped_total{subscriber}`.
`sundae_events_published_total{kind}` counts what was published.

## Server Access

Sundae at its core manages your server authentication and authorization. Authentication verifies the identity of a user, while authorization determines their access rights to a repository.

To manage the server users, access, and repos, you can use the SSH command line interface.

Try `ssh localhost -i ~/.ssh/id_ed25519 -o IdentitiesOnly=yes -p 23231 help` for more info. Make sure
you use your key here.

> **Note** The `IdentitiesOnly` option is used to prevent SSH from using any
> other keys in your `~/.ssh` directory. This is useful when you have multiple
> keys, and you want to use a specific key for Sundae.

For ease of use, instead of specifying the key, port, and hostname every time
you SSH into Sundae, add your own Sundae instance entry to your SSH
config. For instance, to use `ssh sundae` instead of typing `ssh localhost -i
~/.ssh/id_ed25519 -o IdentitiesOnly=yes -p 23231`, we can define a `sundae` entry in our SSH config
file `~/.ssh/config`.

```conf
Host sundae
  HostName localhost
  Port 23231
  IdentityFile ~/.ssh/id_ed25519
  IdentitiesOnly yes
```

Now, we can do `ssh sundae` to SSH into Sundae. Since `git` is also aware of
this config, you can use `sundae` as the hostname for your clone commands.

```sh
git clone ssh://sundae/dotfiles
# make changes
# add & commit
git push origin main
```

> **Note** The `-i` and `-o` parts will be omitted in the examples below for brevity. You
> can add your server settings to your sshconfig for quicker access.

### Authentication

Everything that needs authentication is done using SSH. Make sure you have
added an entry for your Sundae instance in your `~/.ssh/config` file.

By default, Sundae gives read-only permission to anonymous connections to
any of the above protocols. This is controlled by two settings `anon-access`
and `allow-keyless`.

- `anon-access`: Defines the access level for anonymous users. Available
  options are `no-access`, `read-only`, `read-write`, and `admin-access`.
  Default is `read-only`.
- `allow-keyless`: Whether to allow connections that doesn't use keys to pass.
  Setting this to `false` would disable access to SSH keyboard-interactive,
  HTTP, and Git protocol connections. Default is `true`.

```sh
$ ssh -p 23231 localhost settings
Manage server settings

Usage:
  ssh -p 23231 localhost settings [command]

Available Commands:
  allow-keyless Set or get allow keyless access to repositories
  anon-access   Set or get the default access level for anonymous users

Flags:
  -h, --help   help for settings

Use "ssh -p 23231 localhost settings [command] --help" for more information about a command.
```

> **Note** These settings can only be changed by admins.

When `allow-keyless` is disabled, connections that don't use SSH Public Key
authentication will get denied. This means cloning repos over HTTP(s) or git://
will get denied.

Meanwhile, `anon-access` controls the access level granted to connections that
use SSH Public Key authentication but are not registered users. The default
setting for this is `read-only`. This will grant anonymous connections that use
SSH Public Key authentication `read-only` access to public repos.

`anon-access` is also used in combination with `allow-keyless` to determine the
access level for HTTP(s) and git:// clone requests.

#### Local/dev bootstrap

`anon-access` and `allow-keyless` are normally admin-only runtime settings,
which means scripting a fully open server from a cold start would otherwise
require booting with an admin key, waiting for the server to come up, then
SSHing in as that admin to run `settings` commands. For local development
tooling (e.g. standing up a throwaway Git remote for something like Argo CD
to pull from in a dev environment), you can instead set the `SUNDAE_ANON_ACCESS`
and `SUNDAE_ALLOW_KEYLESS` environment variables (or the equivalent
`anon_access`/`allow_keyless` `config.yaml` fields) to grant full,
unauthenticated access from the moment the server starts, with no admin key
and no `settings` command required:

```sh
SUNDAE_ANON_ACCESS=admin-access \
SUNDAE_ALLOW_KEYLESS=true \
  sundae serve
```

> **Warning** This grants anyone who can reach the server full admin access
> with no authentication at all. It is intended strictly for local/dev use on
> a machine or network you trust — never expose a server configured this way
> to an untrusted network. The server logs a warning banner on startup
> whenever this combination is active.
>
> Unlike the `settings` command, these overrides always take precedence over
> the database for as long as they're set — not just on first run. If you
> also try to tighten access via `ssh sundae settings ...` while an override is
> active, the change is saved but has no effect until the override is
> removed; the `settings` command will warn you when this happens.

#### SSH

Sundae doesn't allow duplicate SSH public keys for users. A public key can be associated with one user only. This makes SSH authentication simple and straight forward, add your public key to your Sundae user to be able to access Sundae.

#### HTTP

You can generate user access tokens through the SSH command line interface. Access tokens can have an optional expiration date. Use your access token as the basic auth user to access your Sundae repos through HTTP.

```sh
# Create a user token
ssh -p 23231 localhost token create 'my new token'
ss_1234abc56789012345678901234de246d798fghi

# Or with an expiry date
ssh -p 23231 localhost token create --expires-in 1y 'my other token'
ss_98fghi1234abc56789012345678901234de246d7
```

Now you can access to repos that require `read-write` access.

```sh
git clone http://ss_98fghi1234abc56789012345678901234de246d7@localhost:23232/my-private-repo.git my-private-repo
# Make changes and push
```

### Authorization

Sundae offers a simple access control. There are four access levels,
no-access, read-only, read-write, and admin-access.

`admin-access` has full control of the server and can make changes to users and repos.

`read-write` access gets full control of repos.

`read-only` can read public repos.

`no-access` denies access to all repos.

## User Management

Admins can manage users and their keys using the `user` command. Once a user is
created and has access to the server, they can manage their own keys and
settings.

To create a new user simply use `user create`:

```sh
# Create a new user
ssh -p 23231 localhost user create beatrice

# Add user keys
ssh -p 23231 localhost user add-pubkey beatrice ssh-rsa AAAAB3Nz...
ssh -p 23231 localhost user add-pubkey beatrice ssh-ed25519 AAAA...

# Create another user with public key
ssh -p 23231 localhost user create frankie '-k "ssh-ed25519 AAAATzN..."'

# Need help?
ssh -p 23231 localhost user help
```

Once a user is created, they get `read-only` access to public repositories.
They can also create new repositories on the server.

Users can manage their keys using the `pubkey` command:

```sh
# List user keys
ssh -p 23231 localhost pubkey list

# Add key
ssh -p 23231 localhost pubkey add ssh-ed25519 AAAA...

# Wanna change your username?
ssh -p 23231 localhost set-username yolo

# To display user info
ssh -p 23231 localhost info
```

## Repositories

You can manage repositories using the `repo` command.

```sh
# Run repo help
$ ssh -p 23231 localhost repo help
Manage repositories

Usage:
  ssh -p 23231 localhost repo [command]

Aliases:
  repo, repos, repository, repositories

Available Commands:
  blob          Print out the contents of file at path
  branch        Manage repository branches (bookmarks in jj repositories)
  collab        Manage collaborators
  create        Create a new repository
  delete        Delete a repository
  description   Set or get the description for a repository
  hide          Hide or unhide a repository
  import        Import a new repository from remote
  info          Get information about a repository
  list          List repositories
  mirror        Set or get a repository mirror property
  private       Set or get a repository private property
  private-paths Set or get the Sundae-only paths of a forge-linked repository
  profile       Set or get the default session profile of a repository
  project-name  Set or get the project name for a repository
  rename        Rename an existing repository
  tag           Manage repository tags
  tree          Print repository tree at path

Flags:
  -h, --help   help for repo

Use "ssh -p 23231 localhost repo [command] --help" for more information about a command.
```

To use any of the above `repo` commands, a user must be a collaborator in the repository. More on this below.

### Creating Repositories

To create a repository, first make sure you are a registered user. Use the
`repo create <repo>` command to create a new repository:

```sh
# Create a new repository
ssh -p 23231 localhost repo create icecream

# Create a repo with description
ssh -p 23231 localhost repo create icecream '-d "This is an Ice Cream description"'

# ... and project name
ssh -p 23231 localhost repo create icecream '-d "This is an Ice Cream description"' '-n "Ice Cream"'

# I need my repository private!
ssh -p 23231 localhost repo create icecream -p '-d "This is an Ice Cream description"' '-n "Ice Cream"'

# Help?
ssh -p 23231 localhost repo create -h
```

Or you can add your Sundae server as a remote to any existing repo, given
you have write access, and push to remote:

```
git remote add origin ssh://localhost:23231/icecream
```

After you’ve added the remote just go ahead and push. If the repo doesn’t exist
on the server it’ll be created.

```
git push origin main
```

### Project templates and profiles

New repositories can start from a template and carry the session profile
their agent sessions use:

```sh
# Start from the go-service template, as a git repository
ssh -p 23231 localhost repo create icecream --template go-service --vcs git

# Store the session profile new sessions of the repository start from
ssh -p 23231 localhost repo create icecream --profile claude

# ... and start a session for yourself right away (detached)
ssh -p 23231 localhost repo create icecream --template go-service --start

# Get, set and remove a repository's profile
ssh -p 23231 localhost repo profile icecream
ssh -p 23231 localhost repo profile icecream shell
ssh -p 23231 localhost repo profile icecream --unset
```

Templates are declared in the config file only (there is no environment
form), by the server administrator:

```yaml
projects:
  templates:
    go-service:
      repo: templates/go-service   # an existing Sundae repository (required)
      ref: main                    # branch, tag or commit hash; empty: its HEAD
      subdir: ""                   # copy only this directory, as the new root
      description: Go service with a Containerfile and CI
      profile: claude              # a sessions.profiles entry (optional)
```

`--template` copies the template repository's tree at `ref` (under `subdir`,
when set) into the new repository as one initial commit on the branch its
`HEAD` names. None of the template's history comes along: only the objects of
that tree are copied. The commit is authored and committed by you, as
`<username> <username@host>`, where host is the host of `ssh.public_url`
(Sundae does not know email addresses); its message names the template,
the template repository and its commit. This works the same for `git` and
`jj` repositories; jj gives the commit a change id when it imports it. File
contents are copied unchanged: there are no placeholders. Git LFS objects are
not copied, so a template should not hold LFS files.

Creating from a template needs read access to the template repository, the
same access cloning it needs: a private template is only offered to, and
usable by, those who can read it. Unknown templates, a missing template repository,
ref or subdirectory, and missing access are reported before anything is
created; if the initial commit fails, the new repository is removed again.

A repository's session profile is kept in its git config (`session.profile`),
as forges keep their link; there is no database table. `--profile` sets it,
else the template's `profile`. `repo profile` reads it (anyone who can read
the repository) and sets or removes it (collaborators with write access); it
must name a `sessions.profiles` entry. A new session's profile is the first
of `session start --profile`, the repository's profile, the `sessions.repos`
match and none. `--start` needs agent sessions on, and starts the `main`
session as `session start --detach` does; a failed start leaves the
repository and says so.

`sundae config check` checks the templates: names are DNS labels, `repo` is a
repository name, `ref` is a ref or hash (no revision syntax such as `~1`),
`subdir` stays inside the repository, and `profile` is defined. It cannot
check that the repositories exist; that happens when one is used.

### Nested Repositories

Repositories can be nested too:

```sh
# Create a new nested repository
ssh -p 23231 localhost repo create charmbracelet/icecream

# Or ...
git remote add charm ssh://localhost:23231/charmbracelet/icecream
git push charm main
```

### Mirrors

You can also *import* repositories from any public remote. Use the `repo import` command.

```sh
ssh -p 23231 localhost repo import glow https://github.com/charmbracelet/glow
```

Use `--mirror` or `-m` to mark the repository as a *pull* mirror.

### Forges

Sundae can see your repositories on GitHub and GitLab, import them, and
keep them in sync without ever losing work you pushed only to Sundae.
Unlike a mirror, a forge repository is a normal, writable repository: sync
never rewrites or deletes a branch, and pushing back to the forge is a
separate, explicit command.

Forges are declared in the config file only (there is no runtime "add
forge"), and their tokens only ever come from a file:

```yaml
forges:
  - name: github                    # DNS label: commands, ref namespace, git config
    kind: github                    # github or gitlab
    token_file: /etc/sundae/secrets/github-token
    include: ["me/*", "my-org/**"]  # globs on owner/repo; empty = everything
    exclude: ["me/old-*"]
    sync: 10m                       # scheduled sync, at least 1m (default 10m)
    git_identity:                   # who commits in agent sessions of these repos
      name: Jane Doe
      email: 12345+jane@users.noreply.github.com
  - name: gitlab
    kind: gitlab
    url: https://gitlab.example.com # default https://github.com / https://gitlab.com
    token_file: /etc/sundae/secrets/gitlab-token
    prefix: work                    # import as work/<group>/<project> (default: name)
    # Optional: git over SSH instead of HTTPS (see "Git over SSH" below).
    ssh_key_file: /etc/sundae/secrets/gitlab-ssh/ssh-privatekey
    ssh_known_hosts_file: /etc/sundae/secrets/gitlab-ssh/known_hosts
    ssh_url: ssh://git@gitlab-ssh.example.com:2222   # default ssh://git@<url host>:22
```

- `url` is the forge's web address. The API is derived from it:
  `https://api.github.com` for github.com, `<url>/api/v3` for GitHub
  Enterprise Server, `<url>/api/v4` for GitLab.
- `token_file` is read again for every API call and git operation, so a
  rotated token is picked up without a restart. Discovery needs it: GitHub
  `repo` (or a fine-grained token with Contents read, plus write to push),
  GitLab `read_api` and `read_repository` (`write_repository` to push).
- Each successful listing is stored in `<data>/forge-listings/<forge>.json`
  (mode 0600, no token), so after a restart the Forges tab shows the last
  listing at once, with its age when it is older than the last sync. A
  file listed for another URL or token is ignored. A failed listing keeps
  the stored one.
- `include` and `exclude` match the forge path case-insensitively. `*` does
  not cross `/`, `**` does. Write alternatives as separate entries.
- `prefix` must be unique and must not nest inside another forge's prefix, so
  two forges can never produce the same repository name.
- `git_identity` (optional, `name` and `email`) is the identity commits are
  made as in agent sessions of the forge's repositories; without it they use
  `sessions.git_identity`. It is server-wide like the token: every user's
  sessions of those repositories use it. See "Git identity" under
  [Agent Sessions](#agent-sessions).
- Agent sessions of imported repositories fetch the forge as `origin` and
  run `gh`/`glab` with this forge's token; see "Forge-linked repositories"
  under [Agent Sessions](#agent-sessions).
- `ssh_key_file`, `ssh_known_hosts_file` and `ssh_url` (optional) switch git
  operations to SSH; see "Git over SSH" below.
- Changing forges means editing the file and restarting (the Helm chart rolls
  the pod when its ConfigMap changes). `sundae config check` validates them,
  including that every token file, SSH key and known_hosts file is readable.

The forge host you declare is trusted: Sundae's SSRF guard for
user-supplied remotes (which refuses private addresses) does not apply to it,
so a self-hosted GitLab on a private address works by declaring its `url`.
What the forge API returns is not trusted: a clone URL that is not on the
declared scheme, host, port and base path is rejected, API pagination links
and redirects that leave the host are refused, and git never follows HTTP
redirects.

The `forge` command is only there when at least one forge is configured.
Listing, importing and syncing are for server admins; pushing needs write
access to the repository.

```sh
ssh -p 23231 localhost forge ls [--json]                         # forges, repo counts, last sync, last error
ssh -p 23231 localhost forge repos github [--all] [--json]       # forge repos, imported or not, ahead/behind
ssh -p 23231 localhost forge import github me/tool me/other      # import some
ssh -p 23231 localhost forge import github --all                 # import everything include/exclude let through
ssh -p 23231 localhost forge sync [github [github/me/tool]]      # sync now (also runs every `sync` interval)
ssh -p 23231 localhost forge push github/me/tool [main] [--force-with-lease]
```

**Naming.** `owner/repo` on a forge is imported as `<prefix>/owner/repo`, e.g.
`github/me/tool`; GitLab subgroups nest the same way. A name already taken by
a repository that was not imported from the same forge path is a collision:
that repository is left untouched and its import fails. Importing an
already-imported repository does nothing. A repository private (or GitLab
internal) on the forge is private on Sundae. Imported repositories are
always `jj`.

**Sync.** Upstream branches and tags are fetched into the forge's own
namespace, `refs/remotes/<forge>/heads/*` and `refs/remotes/<forge>/tags/*`,
which the TUI and web views do not list and pushes to Sundae cannot write.
Pruning happens only there. Then, for each upstream branch:

| Local branch | Sync |
| --- | --- |
| missing | created at upstream |
| strictly behind upstream (no local-only commits) | fast-forwarded |
| equal, ahead, or diverged | left alone; ahead/behind reported |
| exists only on Sundae, or deleted upstream | left alone, never deleted |

Upstream tags missing locally are created; an existing tag is never moved.
Every update is a compare-and-swap, so a push landing meanwhile wins. A
branch deleted on Sundae but still upstream is created again by the next
sync.

**Push.** `forge push` pushes one branch (default: the branch `HEAD` points
at) as a fast-forward. If the forge has commits the branch lacks, as of the
last sync, the push is refused and the number of missing commits reported;
if the forge moved after the last sync, the forge refuses it and you are told
to sync first. `--force-with-lease` overwrites the forge branch, but only if
it is still where the last sync saw it.

**Where the link lives.** Each imported repository keeps its link in its own
git config, the way mirrors keep their remote: a remote named after the forge
(`remote.<forge>.url` and fetch refspecs into the namespace) and a `[forge]`
section with `name`, `path`, `defaultbranch`, `lastsync` and `lasterror`.
There is no database table. The token is never written to the repository: git
gets it as an `Authorization: Basic` header scoped to the forge URL through
`GIT_CONFIG_*` environment variables (user name `x-access-token` for GitHub,
`oauth2` for GitLab; both take the token as the password).

**Git over SSH.** By default import, sync and push use HTTPS with the token.
With `ssh_key_file` set they use SSH with that key instead (a deploy key, or
a key on a user account); the API (discovery, `forge repos`) still uses
`token_file`. The key must have no passphrase.

- The remote is built from the forge path and the SSH endpoint,
  `<ssh_url>/<owner>/<repo>.git`, never taken from the API. The endpoint is
  `ssh_url` (`ssh://[user@]host[:port]`, no path; user `git` when omitted),
  defaulting to `ssh://git@<url host>` on port 22. Use it when SSH is on
  another host or port, e.g. `ssh://git@ssh.github.com:443`,
  `ssh://git@altssh.gitlab.com:443`, or a self-hosted GitLab's SSH host.
- Host keys are always checked strictly; an unknown or changed key fails the
  operation. `ssh_known_hosts_file` is a known_hosts file for the SSH host
  (`host` for port 22, `[host]:port` otherwise; hashed entries work). It is
  optional for github.com, ssh.github.com, gitlab.com and altssh.gitlab.com,
  whose published keys are built in, and required for any other host.
- Every operation reads the key and known_hosts again (rotation needs no
  restart), copies them into a private temporary directory (key mode
  `0600`, so the original's owner and mode do not matter to ssh) and removes
  it afterwards. git runs `ssh -F /dev/null` with only that key (no agent),
  only that known_hosts, `StrictHostKeyChecking=yes` and `BatchMode=yes`;
  no HTTP credentials are set.
- Adding, changing or removing the SSH settings takes effect on the next sync
  or push of each repository: `remote.<forge>.url` is rewritten to the new
  transport or endpoint before fetching (back to HTTPS, it becomes the
  listed clone URL, else `<url>/<path>.git`). The ref namespace is
  unchanged.
- `forge ls --json` shows each forge's `transport` (`https` or `ssh`) and
  `ssh_url`. Sundae needs egress to the SSH host and port.

Git LFS objects of forge repositories are not fetched.

### Deleting Repositories

You can delete repositories using the `repo delete <repo>` command.

```sh
ssh -p 23231 localhost repo delete icecream
```

### Renaming Repositories

Use the `repo rename <old> <new>` command to rename existing repositories.

```sh
ssh -p 23231 localhost repo rename icecream vanilla
```

### Repository Collaborators

Sometimes you want to restrict write access to certain repositories. This can
be achieved by adding a collaborator to your repository.

Use the `repo collab <command> <repo>` command to manage repo collaborators.

```sh
# Add collaborator to sundae
ssh -p 23231 localhost repo collab add sundae frankie

# Add collaborator with a specific access level
ssh -p 23231 localhost repo collab add sundae beatrice read-only

# Remove collaborator
ssh -p 23231 localhost repo collab remove sundae beatrice

# List collaborators
ssh -p 23231 localhost repo collab list sundae
```

### Repository Metadata

You can also change the repo's description, project name, whether it's private,
etc using the `repo <command>` command.

```sh
# Set description for repo
ssh -p 23231 localhost repo description icecream "This is a new description"

# Hide repo from listing
ssh -p 23231 localhost repo hidden icecream true

# List repository info (branches, tags, description, etc)
ssh -p 23231 localhost repo icecream info
```

To make a repository private, use `repo private <repo> [true|false]`. Private
repos can only be accessed by admins and collaborators.

```sh
ssh -p 23231 localhost repo private icecream true
```

### Jujutsu (jj) Repositories

Repositories have a VCS kind, `jj` or `git`, set with `--vcs` when you create
them. **When `--vcs` is omitted, new repositories are `jj`; imported
repositories (`repo import`, `forge import`) are always `jj`.** Repositories that existed before this option was added are `git`. The
kind is set once and can't be changed afterwards.

```sh
# jj is the default
ssh -p 23231 localhost repo create icecream
# jj git clone ssh://localhost:23231/icecream.git

# Plain git presentation
ssh -p 23231 localhost repo create icecream --vcs git
```

Storage and transport are always a bare Git repository. jj has no wire
protocol of its own, so you push and fetch with `jj git push` and
`jj git fetch`, and the server never runs `jj` on a repository (the TUI's
Changes tab runs it on a cache copy; see below). The kind only changes how
the repository is presented:

- the clone hint is `jj git clone <url>` in the CLI, TUI and the `go-get` page;
- branches are called bookmarks (`repo bookmark` is an alias of `repo branch`,
  and the TUI tab is "Bookmarks");
- commits show their jj change ID next to the short commit ID in the TUI log,
  and `repo commit` prints the full change ID on its own line. The ID is read from the `change-id` header jj writes
  into pushed commits; commits without it fall back to the short hash;
- when the server has jj (the image includes it), the TUI's Commits tab is
  **Changes**: `jj log` of everything reachable from a bookmark or tag, as jj
  draws it (graph and colours), with <kbd>j</kbd>/<kbd>k</kbd> moving between
  changes, <kbd>enter</kbd> showing `jj show` of one and <kbd>h</kbd> going
  back. jj never runs on the served repository, which it would write its own
  objects and `refs/jj/keep/*` refs into: it runs on a cache copy under
  `<data path>/cache/jj`, a bare repository that borrows the served
  repository's objects (git alternates) and holds a copy of its branches and
  tags, fetched again each time the tab lists the changes. A cache that cannot
  be updated (history rewritten and old objects pruned) is rebuilt. Only what
  was pushed is shown: no operation log, working copy or hidden changes.
  `SUNDAE_JJ_PATH` sets the jj binary (default: `jj` from `PATH`); `off`
  shows jj repositories with the git log.

```sh
jj git clone ssh://localhost:23231/icecream.git
cd icecream
jj describe -m "first commit"
jj bookmark create main -r @
jj git push --bookmark main
```

HTTP responses for repository routes carry an `X-Sundae-VCS` header (`git`
or `jj`) for callers that are authorized to read the repository.

### Repository Branches & Tags

Use `repo branch` and `repo tag` to list, and delete branches or tags. You can
also use `repo branch default` to set or get the repository default branch.

### Repository Tree

To print a file tree for the project, just use the `repo tree` command along with
the repo name as the SSH command to your Sundae server:

```sh
ssh -p 23231 localhost repo tree sundae
```

You can also specify the sub-path and a specific reference or branch.

```sh
ssh -p 23231 localhost repo tree sundae server/config
ssh -p 23231 localhost repo tree sundae main server/config
```

From there, you can print individual files using the `repo blob` command:

```sh
ssh -p 23231 localhost repo blob sundae cmd/sundae/main.go
```

You can add the `-c` flag to enable syntax coloring and `-l` to print line
numbers:

```sh
ssh -p 23231 localhost repo blob sundae cmd/sundae/main.go -c -l

```

Use `--raw` to print raw file contents. This is useful for dumping binary data.

### Repository webhooks

Sundae supports repository webhooks using the `repo webhook` command. You
can create and manage webhooks for different repository events such as _push_,
_collaborators_, and _branch_tag_create_ events.

```
Manage repository webhooks

Usage:
  ssh -p 23231 localhost repo webhook [command]

Aliases:
  webhook, webhooks

Available Commands:
  create      Create a repository webhook
  delete      Delete a repository webhook
  deliveries  Manage webhook deliveries
  list        List repository webhooks
  update      Update a repository webhook

Flags:
  -h, --help   help for webhook
```

## The Sundae TUI

Sundae TUI is mainly used to browse repos over SSH. You can also use it to
browse local repositories with `sundae browse` or running `sundae` within a Git
repository.

```sh
ssh localhost -p 23231
```

It's also possible to “link” to a specific repo:

```sh
ssh -p 23231 localhost -t sundae
```

You can copy text to your clipboard over SSH. For instance, you can press
<kbd>c</kbd> on the highlighted repo in the menu to copy the clone command
[^osc52].

**Moving around.** <kbd>j</kbd>/<kbd>k</kbd> (or the arrows) move in every
list, <kbd>H</kbd>/<kbd>L</kbd> switch to the previous and next tab (as
<kbd>shift+tab</kbd>/<kbd>tab</kbd> do; <kbd>1</kbd>–<kbd>n</kbd> jump to a
home tab), and <kbd>h</kbd>/<kbd>l</kbd> move out and in: back from a file
or diff to its list, from the Signal history to the sessions, and into a
directory, a commit or the history. The help line reads the same on every
tab: move, the main action, the tab's keys, filter, tabs, `? more`. Keys
are colour-coded: the main action's key (<kbd>enter</kbd>) in pink, keys
that delete something, and their words, in red, the rest in blue.
Results show on the line above the help, on every page: `✓ Deleted infra /
claude-1.` in green, `✗ …` in red, `Deleting me/dotfiles …` while it runs.
A key inside a message reads as on the help line (`r retry`, `u sync`).

**Forms are modal.** The new-session and new-repository forms open in
NORMAL mode (the badge at the top right): <kbd>j</kbd>/<kbd>k</kbd> move
between fields (or rows of a repository list), <kbd>h</kbd>/<kbd>l</kbd>
change a choice or a yes/no, <kbd>space</kbd> picks, <kbd>enter</kbd>
submits and <kbd>esc</kbd> cancels (first clearing a filter). On a text
field or a list that filters, <kbd>/</kbd> (or <kbd>i</kbd>) starts TYPING:
keys go to the field until <kbd>enter</kbd> or <kbd>esc</kbd> ends it, and
<kbd>tab</kbd> moves on. The focused field has a `▸` and says what
<kbd>/</kbd> does there. No repository is picked when the new-session form
opens from the Sessions tab; <kbd>s</kbd> on a repository picks it.

The home page has tabs; while a form or filter is open, the keys stay with
it. A key means one thing on every tab and in a repository:

| Key | Meaning |
| --- | --- |
| <kbd>enter</kbd> | open, or attach to a session |
| <kbd>n</kbd> / <kbd>s</kbd> | new (repository, session) / new session for the highlighted repository |
| <kbd>d</kbd> | delete, after a confirm |
| <kbd>r</kbd> | refresh: read the tab again (`r retry` after a failure) |
| <kbd>u</kbd> | sync with the forge: a forge, a repository, or a session's checkouts |
| <kbd>p</kbd> | push to the forge, after a confirm |
| <kbd>i</kbd> / <kbd>I</kbd> | import / import all shown |
| <kbd>A</kbd> / <kbd>R</kbd> | add / remove a session's repositories |
| <kbd>z</kbd> | suspend or resume a session |
| <kbd>c</kbd> | copy (a command, a name, the content) |
| <kbd>l</kbd> / <kbd>h</kbd> | in / out: the Signal history, a directory, a change; back |
| <kbd>a</kbd> | attention only, in the Signal history |
| <kbd>/</kbd> / <kbd>esc</kbd> | filter / clear it, cancel, back |
| <kbd>space</kbd> / <kbd>:</kbd> | the row's actions / every action |

Paging is <kbd>pgup</kbd>/<kbd>pgdn</kbd> (or <kbd>b</kbd>/<kbd>f</kbd>);
<kbd>d</kbd> and <kbd>u</kbd> scroll half a page only in text (a README, a
file, a diff), where nothing is deleted or synced. A file view toggles line numbers with <kbd>#</kbd>,
blame with <kbd>b</kbd> and the Markdown preview with <kbd>v</kbd>.
On a Repositories, Sessions or Forges row, <kbd>space</kbd> or <kbd>.</kbd>
opens a menu of what you can do with it, each with its key, showing only the
actions allowed for that row: <kbd>↑</kbd>/<kbd>↓</kbd> (or <kbd>j</kbd>/<kbd>k</kbd>)
move, <kbd>enter</kbd> (or <kbd>l</kbd>) runs the highlighted action, an
action's key runs it directly (exactly as pressing it on the row does,
confirms included), and <kbd>esc</kbd>, <kbd>h</kbd>, <kbd>space</kbd> or
<kbd>.</kbd> close it.
<kbd>:</kbd> opens the command palette: every action of every tab in one
list, e.g. `Sessions › Delete  d`, the tab switches (`Go to Forges`) and a sync
of each listed forge (`Forges › Sync forge github`). Type to filter (every
word must appear in the label), <kbd>↑</kbd>/<kbd>↓</kbd> move,
<kbd>enter</kbd> switches to the action's tab and runs it as its key does
(confirms included), <kbd>esc</kbd> closes. Row actions are for each tab's
selected row; forges appear once the Forges tab has listed them. When agent sessions are on and you are signed in with a key, a
**Sessions** tab lists your agent sessions, what needs you first, and the
header counts the ones blocked, errored, done and working. In it:
<kbd>enter</kbd> attaches (a status bar on the bottom row names the
session; <kbd>Ctrl-]</kbd>, or <kbd>~.</kbd> after a newline, comes back to
this tab with the session's row selected, the program still running, and
<kbd>enter</kbd> goes back), <kbd>n</kbd> starts a session (pick any number of repositories with
<kbd>space</kbd>, a name and a profile), <kbd>A</kbd> and <kbd>R</kbd> add
repositories to the highlighted session or remove some, <kbd>u</kbd> syncs it
with its forges (see below), <kbd>d</kbd> deletes it, its sandbox and its
storage after a confirm, <kbd>z</kbd> suspends or resumes it, <kbd>c</kbd>
copies its `session attach` command, and <kbd>/</kbd> filters. Below the list, **Signals · *session***
shows the highlighted session's latest signals, newest first, and follows the
cursor (on short or narrow terminals, just its latest signal on one line).
<kbd>l</kbd> opens the full **Signal history**: the
`session signals` feed, live, newest first (<kbd>/</kbd> filters,
<kbd>a</kbd> shows only what needs you, <kbd>g</kbd> goes back to the top
and follows new signals); <kbd>h</kbd> or <kbd>esc</kbd> goes back.
When the sessions cannot be listed (a runtime is unreachable; `OpenShell
gateway unreachable` when every session runs on OpenShell) the tab says so
with the cause, and <kbd>r</kbd> retries; the
other tabs keep working.

<kbd>u</kbd> (**Sync with forge**, also in the action menu) brings a
session's checkouts up to date without attaching. For a server admin, it
first syncs each repository imported from a forge, as `forge sync` does.
Then it resumes the session if it is suspended, renews the sandbox's git
credentials, and runs `jj git fetch` or `git fetch` in each checkout. A jj
checkout whose working-copy change is empty and has no description moves to
a new change on `trunk()`; a git checkout fast-forwards to its upstream.
Local work is never moved or lost: a checkout with work, a diverged branch
or no upstream is only fetched, and the notice says so.

On **Repositories**, each title line carries badges: your sessions of the
repository (the most urgent state and how many), and, when forges are
configured, where it comes from (`local`, or the forge with `↑n ↓n` commits
ahead and behind its default branch as of the last sync). They follow status
changes and forge syncs live and drop off on narrow terminals. <kbd>s</kbd>
opens the new-session form with the highlighted repository picked,
<kbd>d</kbd> deletes it after a confirm (with write access, as `repo
delete`), and <kbd>n</kbd> opens the
new-repository form (for whoever may run `repo create`): name, description,
VCS, template (those you can read), session profile, private, and whether to
start a session. On success the new repository is selected; with "Start
session" the Sessions tab starts one, named as its own new-session form
names them, and attaches to it. Inside a repository, a
**Sessions** tab after Tags lists that repository's sessions and signals with
the same keys, and the status bar ends with the attention summary.

When forges are configured, server admins (the same people who may run
`forge import` and `forge sync`) get a **Forges** tab: every forge with its
repositories, each `imported` (with ahead/behind and last sync) or `not
imported`. A forge that cannot be listed says why once, in its header; a
rejected token points at `forges[].token_file`.
<kbd>i</kbd> imports the highlighted repository, <kbd>I</kbd> imports all
shown (the <kbd>/</kbd> filter narrows them); both import jj repositories
after a confirm in the highlighted row,
<kbd>u</kbd> syncs the forge on its header or the repository on its row
(<kbd>r</kbd> only reads the tab again),
<kbd>p</kbd> pushes the repository's branch to the forge after a confirm
naming it (fast-forward only; a refusal says why), and <kbd>enter</kbd> opens
the imported repository. Imports, syncs and pushes run in the background with
their progress and outcome in the rows; syncs from the schedule or the command
line show up live.

[^osc52]:
    Copying over SSH depends on your terminal support of OSC52. Refer to
    [go-osc52](https://github.com/aymanbagabas/go-osc52) for more information.

## Hooks

Sundae supports git server-side hooks `pre-receive`, `update`,
`post-update`, and `post-receive`. This means you can define your own hooks to
run on repository push events. Hooks can be defined as a per-repository hook,
and/or global hooks that run for all repositories.

You can find per-repository hooks under the repository `hooks` directory.

Globs hooks can be found in your `SUNDAE_DATA_PATH` directory under
`hooks`. Defining global hooks is useful if you want to run CI/CD for example.

For forge-linked repositories (see [Forges](#forges)), Sundae forwards a
push to the forge in `pre-receive`, after the global `pre-receive` hook
accepts it. Custom `update` hooks run after the forward, and extra
`pre-receive.d` scripts cannot stop it (every script runs), so neither should
refuse refs of those repositories: the forge would keep a branch Sundae
refused (an `update` hook refusal is reported to the pusher and logged).

Here's an example of sending a message after receiving a push event. Create an
executable file `<data path>/hooks/update`:

```sh
#!/bin/sh
#
# An example hook script to echo information about the push
# and send it to the client.

refname="$1"
oldrev="$2"
newrev="$3"

# Safety check
if [ -z "$GIT_DIR" ]; then
        echo "Don't run this script from the command line." >&2
        echo " (if you want, you could supply GIT_DIR then run" >&2
        echo "  $0 <ref> <oldrev> <newrev>)" >&2
        exit 1
fi

if [ -z "$refname" -o -z "$oldrev" -o -z "$newrev" ]; then
        echo "usage: $0 <ref> <oldrev> <newrev>" >&2
        exit 1
fi

# Check types
# if $newrev is 0000...0000, it's a commit to delete a ref.
zero=$(git hash-object --stdin </dev/null | tr '[0-9a-f]' '0')
if [ "$newrev" = "$zero" ]; then
        newrev_type=delete
else
        newrev_type=$(git cat-file -t $newrev)
fi

echo "Hi from Sundae update hook!"
echo
echo "RefName: $refname"
echo "Change Type: $newrev_type"
echo "Old SHA1: $oldrev"
echo "New SHA1: $newrev"

exit 0
```

Now, you should get a message after pushing changes to any repository.

## A note about RSA keys

Unfortunately, due to a shortcoming in Go’s `x/crypto/ssh` package, Sundae
does not currently support access via new SSH RSA keys: only the old SHA-1
ones will work.

Until we sort this out you’ll either need an SHA-1 RSA key or a key with
another algorithm, e.g. Ed25519. Not sure what type of keys you have?
You can check with the following:

```sh
$ find ~/.ssh/id_*.pub -exec ssh-keygen -l -f {} \;
```

If you’re curious about the inner workings of this problem have a look at:

- https://github.com/golang/go/issues/37278
- https://go-review.googlesource.com/c/crypto/+/220037
- https://github.com/golang/crypto/pull/197

## License

Sundae is released under the [MIT license](LICENSE).

Sundae is a fork of [Soft Serve](https://github.com/charmbracelet/soft-serve),
Copyright (c) 2021-2023 Charmbracelet, Inc, also MIT licensed. Charm's
copyright notice is kept in [LICENSE](LICENSE) alongside the fork's.
