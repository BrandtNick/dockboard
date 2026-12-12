# Dockboard

[![CI](https://github.com/BrandtNick/dockboard/actions/workflows/ci.yml/badge.svg)](https://github.com/BrandtNick/dockboard/actions/workflows/ci.yml)

A themed terminal dashboard for Docker. Watch containers live, read their logs, and clean up images, volumes and networks without leaving the keyboard.

![dockboard showing a Compose stack with live CPU and memory charts](docs/screenshot.svg)

## Features

- **Containers:** live list driven by Docker events, with CPU and memory sparklines and a stats panel for the selected container
- **Compose:** containers grouped by project with stack-wide start, stop, restart, up and down
- **Actions:** start, stop, restart, delete (with confirmation) and open a shell in a container
- **Logs:** streaming log viewer with follow, search with highlights, timestamps and line wrap
- **Images, volumes and networks:** disk usage summaries including build cache, delete, prune, prune-all and system prune, each behind a confirm dialog
- **Bulk actions:** stop, restart or remove many containers at once, limited to the current filter
- **Security scanning:** scan images with Trivy or Grype and see severity counts per image and the full findings
- **Themes:** Tokyo Night, Gruvbox, Nord, Synthwave, Matrix and Solarized Light, each with its own background, switchable while running and remembered between runs

## Requirements

- Docker with a reachable daemon (local socket or `DOCKER_HOST`)
- The `docker` CLI on your `PATH`, only for opening shells and Compose actions
- [Trivy](https://trivy.dev) or [Grype](https://github.com/anchore/grype) on your `PATH`, only for vulnerability scans
- Go 1.27 or newer to build

## Install

```sh
go install github.com/BrandtNick/dockboard/cmd/dockboard@latest
```

Or build from a checkout:

```sh
go build -o bin/dockboard ./cmd/dockboard
./bin/dockboard
```

## Usage

```sh
dockboard                    # theme from the config file, else tokyonight
dockboard --theme synthwave  # override the theme for this run
```

dockboard connects the same way the `docker` CLI does: through `DOCKER_HOST` and the other `DOCKER_*` variables, or the local socket. If the daemon is unreachable, the header says so and dockboard keeps retrying.

## Keys

### Everywhere

| Key | Action |
|---|---|
| `tab` / `shift+tab` | Next / previous tab |
| `1`–`4` | Jump to a tab |
| `T` | Next theme (saved to the config file) |
| `o` / `O` | Sort by the next column / reverse the sort (the sorted column shows ▲ or ▼) |
| `?` | Full help |
| `q`, `ctrl+c` | Quit |

### Containers

| Key | Action |
|---|---|
| `↑`/`k`, `↓`/`j`, `g`, `G`, `pgup`, `pgdn` | Move |
| `s` / `x` / `r` | Start / stop / restart |
| `d` | Delete (running containers are killed first, after confirmation) |
| `X` / `R` / `D` | Stop all running / restart all running / remove all stopped, among the containers shown (so a filter narrows them) |
| `c` | Group by Compose project, or show a flat list |
| `enter` | Fold or unfold the project under the cursor |
| `s` / `x` / `r` on a project | Start / stop / restart the whole stack |
| `u` / `d` on a project | `docker compose up -d` / `docker compose down` (asks first) |
| `e` | Shell into the container (bash if present, else sh) |
| `l` | Open logs |
| `p` | Show or hide the stats panel |
| `/`, `esc` | Filter by name or image, clear the filter |

### Logs

| Key | Action |
|---|---|
| `↑`/`↓`, `pgup`/`pgdn`, `g`/`G` | Scroll; scrolling up pauses follow, `G` resumes it |
| `f` | Toggle follow |
| `/`, `n`/`N` | Search, next/previous match |
| `t` / `w` | Toggle timestamps / line wrap |
| `←`/`→` | Scroll sideways when wrap is off |
| `esc` | Clear the search, then go back |

### Images, Volumes, Networks

| Key | Action |
|---|---|
| `d` | Delete the selected item |
| `P` | Prune: dangling images, unused anonymous volumes, unused custom networks |
| `A` | Prune all unused: every unused image, or every unused volume including named ones (Images and Volumes) |
| `S` | System prune: stopped containers, unused networks, dangling images and build cache; volumes are kept (Images) |
| `v` / `enter` | Scan the image for known vulnerabilities / show the findings (Images) |
| `/`, `esc` | Filter, clear the filter |

## Themes

Press `T` to cycle. Each theme paints the terminal background while dockboard runs; your own colors come back when it exits.

| | |
|---|---|
| **tokyonight** (default)<br><img src="docs/themes/tokyonight.svg" width="420" alt="tokyonight theme"> | **gruvbox**<br><img src="docs/themes/gruvbox.svg" width="420" alt="gruvbox theme"> |
| **nord**<br><img src="docs/themes/nord.svg" width="420" alt="nord theme"> | **synthwave**<br><img src="docs/themes/synthwave.svg" width="420" alt="synthwave theme"> |
| **matrix**<br><img src="docs/themes/matrix.svg" width="420" alt="matrix theme"> | **solarized-light**<br><img src="docs/themes/solarized-light.svg" width="420" alt="solarized-light theme"> |

## Configuration

dockboard reads `$XDG_CONFIG_HOME/dockboard/config.yaml`, usually `~/.config/dockboard/config.yaml`. The file is optional and is created when you switch themes with `T`.

```yaml
theme: gruvbox   # tokyonight, gruvbox, nord, synthwave, matrix or solarized-light
```

The original theme names (`dark`, `light`, `catppuccin`, `dracula`) still work and load their closest replacement.

Unknown keys are rejected with an error naming the file, so typos do not pass silently. The `--theme` flag overrides the file.

## Development

```sh
make run       # go run ./cmd/dockboard
make test      # unit tests, no Docker needed
make lint      # golangci-lint
go test -tags integration ./internal/docker   # read-only checks against the local daemon
```

The UI is tested against an in-memory fake of the Docker client (`internal/docker/dockertest`), so tests never touch your containers.

The screenshots are rendered from made-up demo containers, not a real daemon: `go run ./internal/tools/screenshot -all`. To record an animated demo against your own daemon, install [VHS](https://github.com/charmbracelet/vhs) and run `vhs demo.tape`.

## Roadmap

Ideas not built yet:

- **Remote hosts:** connect to other daemons over `DOCKER_HOST=ssh://...`, with a switcher between Docker contexts
- **Mouse support:** clickable tabs and rows
