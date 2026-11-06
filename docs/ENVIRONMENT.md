# Development environment

The bootstrap environment provides Git, GitHub CLI, jq, ripgrep, and SQLite. It does not choose a product language, run services, create an application database, or load credentials.

Nix pins the devenv CLI through `flake.nix` and its generated `flake.lock`. The native devenv configuration is in `devenv.nix` and `devenv.yaml`; its generated `devenv.lock` pins the environment inputs. The two lockfiles have different responsibilities and both belong in Git.

## Requirements

- Nix with flakes and the `nix-command` feature enabled, on macOS or Linux.
- Git, to obtain this repository.
- Network access for the first download of uncached inputs and packages.
- Optional: direnv with its hook enabled in your shell for automatic activation.

The launcher uses Nix's package cache and does not modify a global Nix profile. No separate global devenv installation is required.

## Explicit entry

From this repository:

```sh
nix run . -- shell
```

Run one command without an interactive shell:

```sh
nix run . -- --no-tui shell -- sqlite3 :memory: 'select 1;'
```

Run other native devenv commands through the same pinned launcher, for example:

```sh
nix run . -- version
nix run . -- info
```

These commands must start in the Limitless checkout, where the devenv configuration lives. Once inside the interactive shell, change to a sibling repository as needed.

Use the Git-backed `.` reference for this launcher. Newly created Nix source files must be added to Git before Nix can see them; tracked edits are visible without committing. Avoid a `path:.` reference here because it can include ignored local state or credentials in the Nix source snapshot.

## Automatic activation

Review `.envrc`, then enable automatic activation for this checkout:

```sh
direnv allow .
```

The file builds the locked CLI into an ignored `.direnv/devenv-cli` symlink, keeping it reachable for Nix garbage collection, and loads devenv's matching direnv integration. Errors while building the launcher or obtaining the integration script stop activation.

For the shared Forkabl layout:

```text
forkabl/
  .envrc -> limitless/env/workspace.envrc
  limitless/
  litegit/
  litelist/
```

The versioned `env/workspace.envrc` template sources `limitless/.envrc`. To install it on a fresh workspace where the root `.envrc` does not already exist:

```sh
cd ~/projects/forkabl
ln -s limitless/env/workspace.envrc .envrc
direnv allow .
direnv allow limitless
```

Review both the template and the sourced `.envrc` before authorizing them. The root symlink and approvals are already installed on the bootstrap machine.

From either sibling repository, this explicit form loads shared tooling while preserving the current working directory:

```sh
direnv exec .. sqlite3 :memory: 'select 1;'
```

`DEVENV_ROOT` remains the Limitless checkout. This shared environment currently contains tools only. Future repository runtimes, databases, ports, and worktree state need their own ownership and must not accidentally share this root.

## Intentional updates

Update the launcher input and then the environment inputs from the Limitless checkout:

```sh
nix flake update nixpkgs
nix run . -- update
nix run . -- --no-tui shell -- sqlite3 :memory: 'select 1;'
git diff -- flake.lock devenv.lock
```

Review and commit the generated lock changes together with any configuration edits. Do not hand-edit either lockfile. Ordinary activation uses their existing pins; updating dependencies is a separate operation.

## Bootstrap verification

Verified on 2026-11-06 on `aarch64-darwin` with the Git-backed launcher and shared direnv activation:

| Tool | Version |
| --- | --- |
| devenv | 2.4.0 |
| Git | 2.56.0 |
| GitHub CLI | 2.103.3 |
| jq | 1.8.2 |
| ripgrep | 15.2.0 |
| SQLite | 3.53.3 |

The launcher and environment initially pin nixpkgs revision `6dadaf4375be35033e1c84395adbd53ff5fded96`. Checks cover command startup, tool resolution into the Nix store, an in-memory SQLite query, shell syntax, unchanged lockfiles during activation, and preservation of the sibling checkout's working directory.

The flake declares ARM and x86 variants for macOS and Linux. The `x86_64-linux` launcher evaluates to devenv 2.4.0. Linux execution and other host architectures have not been tested; a fresh Linux execution check belongs to the next environment validation milestone.
