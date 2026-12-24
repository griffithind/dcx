# Changelog

## 0.8.3 (2026-12-24)

- `dcx down` keeps the workspace's SSH host key, so the next `dcx up` has the
  same one and clients that saved it don't warn. `dcx clean` removes it.

## 0.8.2 (2026-11-26)

- `dcx shell` is an alias of `dcx ssh` again.

## 0.8.1 (2026-11-21)

- `dcx upgrade` replaces dcx with the latest release: the binary is checked
  against the release's `checksums.txt`, must report the release's version
  when run, and replaces the old one in one rename, so a failed upgrade
  leaves dcx as it was. `--check` only reports whether a newer release
  exists. A dcx built from source is left alone. From 0.8.0, upgrade once
  more with the install command; after that, `dcx upgrade`.
- Terminal titles name the machine running the container
  (`ouzoerp@laptop:/workspaces/ouzoerp`), so a tab into a local container
  and one into the same project on a remote machine tell apart, through
  any number of ssh hops. Every interactive session (`dcx ssh`,
  `ssh <alias>`) saves the terminal's title, sets this one, and restores
  the saved title when it ends; commands' output is left as printed. Shells without dcx's integration
  get the title too. Run `dcx up` once to update the agent.
- `dcx ssh` runs plain `ssh <alias>` again, so terminal titles show that
  instead of the shared-connection options: those moved into the
  workspace's SSH config block, for dcx's own connections only. Run
  `dcx up` once to rewrite the block; until then `dcx ssh` connects
  without sharing.

## 0.8.0 (2026-11-21)

dcx now follows the official devcontainers/cli wherever a `devcontainer.json`
means the same thing to both ([docs/compatibility.md](docs/compatibility.md)).
Existing containers keep working; `dcx up --recreate` picks up every change.

### Upgrading

- **Upgrade dcx** by running the install command again (`dcx upgrade` is gone).
- **After upgrading**, the first `dcx up` may report drift or say the container
  was created by an older dcx: run `dcx up --recreate` when convenient.
- **OpenSSH client required**: `dcx ssh` and container lifecycle hooks use it.
- **`docker compose` plugin required** to resolve compose configs, also for
  `dcx status` and `dcx config` (no running daemon needed).
- **Lockfiles written by an older dcx** fail with a hint: run `dcx lock`.
- **Old files** are cleaned up as you go: host keys move into
  `~/.dcx/workspaces/<id>/` when next used, and `dcx clean` removes what is
  left in `~/.dcx/hostkeys`, `locks` and `compose`. Old feature cache entries
  (`~/.cache/dcx/features/<16 hex digits>`) can be deleted.

### Commands

- Removed: `dcx shell`, `dcx exec` (use `dcx ssh`, `dcx ssh -- <cmd>` or
  `ssh <alias>`), `dcx ssh info` (`dcx status`, `dcx doctor`), `dcx plan`,
  `dcx debug` (`dcx status --detailed --json`), `dcx upgrade`, and `dcx run`
  with `customizations.dcx.shortcuts` (ignored if present).
- `dcx ssh` connects (it used to print the command).
- `dcx restart --rebuild` is no longer skipped by `shutdownAction: "none"`;
  `dcx down --volumes` also removes a single container's named volumes.
- `dcx build` uses build secrets, `--pull` and `--no-cache` as `up` does,
  including compose services.
- A relative `--config` is relative to the current directory.

### Output

- Data goes to stdout, progress and warnings to stderr; `--quiet` silences
  progress; colour is off when not on a terminal.
- JSON keys are camelCase; `list --json` calls the plan `planType`.
- Tables draw `│` columns with a rule under the header.

### Configuration

- Read like the official CLI: numbers and booleans in env maps and
  `build.args`, a string `build.cacheFrom`, legacy `dockerFile`/`context`
  next to `build`, a UTF-8 BOM; case-sensitive property names; every string
  substituted once (`customizations` and `hostRequirements` too).
- `dockerComposeFile` with `image` or `build` is rejected; `image` with
  `build` builds and tags the image.
- Without `build.context` the context is the Dockerfile's directory;
  absolute paths are used as they are.
- `"workspaceMount": ""` means no mount; `${localEnv:VAR:default}` uses the
  default only when `VAR` is unset.
- Image metadata applies to Dockerfile and compose configs too (from the
  image they build `FROM`), is variable-substituted, no longer supplies
  `workspaceFolder`, `workspaceMount`, `runArgs` or `features`, and a bad
  property drops only that property.
- `initializeCommand` runs on every `up`, before dcx reads anything else, so
  it can generate compose files, Dockerfiles or features.
- A config outside the default locations is its own environment.
- Changed inputs that are not edits (a `${localEnv:…}` value, a moved feature
  tag) are reported as drift instead of recreating the container.
- `hostRequirements` CPU/memory and a missing GPU warn instead of failing.

### Workspace, ports and compose

- The git repository containing the workspace is mounted; `workspaceFolder`
  only sets the working directory.
- `forwardPorts` without a host address and `appPort` numbers publish on
  `127.0.0.1`; `appPort` strings are passed as written; ranges work;
  duplicates and ports the compose file publishes are published once.
- Compose is read through `docker compose config` (all profiles), so `.env`,
  `extends`, `include` and override files in other folders behave as in
  compose. Services that build through `extends`/`include` may be recreated
  once. Only `runServices` and the primary service are built; a stopped
  environment starts with `up -d --no-recreate`.
- `runArgs` `--name` names the container; a compose file's own volume wins
  over a same-named `mounts` volume.

### Features and lockfile

- `devcontainer-lock.json` uses the official format (keys as written,
  integrity is the manifest digest); `up`/`build` write it when it is an
  empty file.
- Install order follows the official rounds: `installsAfter` is honoured,
  `overrideFeatureInstallOrder` is a priority, a dependency with other
  options installs again.
- Features install as root; options reach only their own feature;
  `containerEnv` is set before install; `_CONTAINER_USER` falls back to the
  compose `user` or the image's `USER`.
- Legacy short ids are mapped; references without a registry, absolute or
  out-of-tree local paths and plain-http tarballs are rejected; `false`
  installs with defaults; a user mount wins over a feature mount.
- Fetched features are stored by digest, so workspaces pinning different
  versions can build at once.

### Users, environment and hooks

- `/etc/environment` holds the container's environment, never `remoteEnv`.
- The UID update applies to the image's or compose service's user when there
  is no `remoteUser`; numeric users are left alone.
- Sessions without a configured user run as the image's user by name, with
  its login shell. `userEnvProbe` defaults to `loginInteractiveShell`.
- Hooks run over OpenSSH, on a pseudo-terminal when dcx runs in one; a
  failing parallel command no longer stops the others.

### Runtime

- Containers are created without `-t -i -w`; the keep-alive is a `sleep 1`
  loop; without buildx, images build with `docker build` (features still
  need buildx).
- Containers carry the merged `devcontainer.metadata` label, so editors that
  attach see `remoteUser` and the rest.
- The agent runs as root and switches to the session user.
- dcx builds with Go 1.27 and has fewer dependencies (no pterm, no
  self-update library, no in-process SSH client).
- `dcx up` makes far fewer docker calls: a plain create takes about 0.7 s
  instead of 3.3 s, starting a stopped container 0.5 s. The agent sets the
  container up itself in one call (secrets, /etc/environment, the
  environment probe, its listener); the agent binary and lifecycle markers
  are copied, not written by `docker exec`; commands no longer check the
  daemon before starting.
- `dcx ssh` and container hooks share one SSH connection per workspace and
  SSH agent, kept for 10 minutes after the last session: `dcx ssh -- cmd`
  takes about 20 ms instead of 150 ms. A shell with another SSH agent gets
  its own connection, so agent forwarding is always the shell's. Plain
  `ssh <alias>` is unchanged.
- Secret commands (`customizations.dcx.secrets` and `buildSecrets`) run at
  the same time instead of one after another; when one fails, the others
  are stopped.
- Compose build secrets work with buildx versions whose `bake` asks for
  `--allow=fs.read=…` to read files outside the build context.
- Reconnecting to a container whose agent stopped no longer reruns
  `postStartCommand` when the container had started within the same second
  as the last one.
  Runtime secrets are now owned by the user's group too.
