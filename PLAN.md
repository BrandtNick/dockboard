# dockboard: Docker TUI dashboard plan

_Started as "dashy"; renamed to dockboard after v1._

A polished, themed terminal dashboard for Docker, built in Go with Bubble Tea.

## Goals (v1)

1. Live container list with start/stop/restart/remove/exec-shell hotkeys
2. Live CPU/memory sparklines and a per-container stats chart
3. Streaming log viewer with follow, search and filter
4. Images, volumes and networks tabs with disk usage and prune
5. Polished look: color themes, smooth resizing, discoverable keybindings

Out of scope for v1: Compose stack grouping, remote hosts over SSH, Kubernetes, Swarm.

## Stack

| Concern | Choice |
|---|---|
| Language | Go (latest stable) |
| TUI framework | Bubble Tea v2 (`charm.land/bubbletea/v2`) |
| Widgets | Bubbles v2 (`charm.land/bubbles/v2`: table, viewport, textinput, help, key, spinner) |
| Styling | Lip Gloss v2 (`charm.land/lipgloss/v2`) |
| Charts | Hand-rolled block sparklines and area charts (`internal/ui/components/chart.go`). ntcharts v2 supports Bubble Tea v2, but table cells need plain styled text, not chart models |
| Docker API | Official Go SDK (`github.com/moby/moby/client`; confirm module path at `go get` time) |
| Config | YAML at `~/.config/dockboard/config.yaml` |
| Tests | Fake Docker client behind an interface + `teatest` golden snapshots |
| Demo GIFs | `charmbracelet/vhs` |

## Architecture

```
cmd/dockboard/main.go      entrypoint, flags, config load
internal/docker/           thin wrapper over the SDK, behind a DockerAPI interface
  client.go                list/inspect/actions
  events.go                docker events stream -> tea.Msg
  stats.go                 stats stream -> ring buffers
  logs.go                  log stream (demuxed stdout/stderr)
internal/ui/
  app.go                   root model: tabs, routing, global keys, resize
  containers/              list + detail pane (stats, inspect)
  logs/                    viewport + search
  images/ volumes/ networks/
  components/              confirm dialog, toast, status bar, help overlay
internal/theme/            palettes + lipgloss styles (tokyonight, gruvbox, nord, synthwave, matrix, solarized-light)
internal/config/           config file + defaults
```

Key design decisions:

1. **Event-driven, not polling.** Subscribe to `docker events` and refresh only what changed. A 5 s fallback refresh covers missed events.
2. **Stats via streams.** One stats stream per *visible* container, stopped when it scrolls off-screen. Each feeds a 60-sample ring buffer for sparklines.
3. **All Docker I/O in `tea.Cmd`s.** The UI goroutine never blocks; results come back as messages.
4. **Exec shell** uses `tea.ExecProcess` with `docker exec -it <id> sh` (falls back from `bash`), so the TUI suspends and resumes cleanly.
5. **Destructive actions** (remove, prune) always go through a confirm dialog.

## Layout

```
┌ dockboard ─ Containers  Images  Volumes  Networks ──────────── docker 29.10 ┐
│ NAME          IMAGE         STATUS    CPU        MEM         PORTS      │
│ ▶ api         app:1.4       Up 3h     ▂▃▅▇▅ 12%  ▃▃▄▄ 210M   8080→80   │
│   postgres    postgres:17   Up 3h     ▁▁▂▁▁  1%  ▅▅▅▅ 480M   5432      │
│   redis       redis:7       Exited    -          -                      │
├─────────────────────────────────────────────────────────────────────────┤
│ api · CPU/MEM last 60s  [chart]          │ inspect: env, mounts, ports  │
└ s start  x stop  r restart  d delete  e shell  l logs  / filter  ? help ┘
```

## Build phases

| # | Phase | Deliverable | Estimate |
|---|---|---|---|
| 0 | Setup | Go installed, `go mod init`, Makefile (`run`, `test`, `lint`), golangci-lint | 30 min |
| 1 | Skeleton | Tabbed root model, theme package, keymap, help bar, resize handling | 2–3 h |
| 2 | Containers | Live list via events, actions, exec shell, filter, confirm dialog | 4–5 h |
| 3 | Stats | Sparkline columns, detail chart, ring buffers, stream lifecycle | 3–4 h |
| 4 | Logs | Streaming viewport, follow toggle, `/` search with highlight, timestamps | 3–4 h |
| 5 | Resources | Images/volumes/networks tabs, `docker system df` usage, prune with confirm | 3–4 h |
| 6 | Polish | Theme switcher (`t`), config file, toasts, empty/error states, README + VHS GIF | 3–4 h |

Total: about 3 focused days.

## Definition of done per phase

1. Works against the local Docker daemon (`make run`)
2. Unit tests for the docker wrapper using the fake client
3. One `teatest` golden snapshot for the new view
4. No blocking calls in `Update`

## Risks

1. **Stats cost with many containers.** Mitigation: stream only visible rows; cap at 20 concurrent streams.
2. **SDK module path churn** (moby split the client into its own module). Mitigation: pin the version in `go.mod` at phase 0.
3. **Terminal color support varies.** Mitigation: lipgloss adaptive colors; test in a 256-color and a truecolor terminal.
4. **Daemon unreachable or permission denied.** Mitigation: a clear error screen that names `DOCKER_HOST` and the docker group fix.

## Later (v2 ideas)

1. ✅ Done: Compose-aware grouping with stack up/down
2. Remote hosts via `DOCKER_HOST=ssh://...` with a context switcher
3. Mouse support and clickable tabs
4. ✅ Done: bulk "all" operations, each behind a confirm dialog that lists what will go and how much space it frees:
   - Prune all unused images, not just dangling ones (`docker image prune -a`)
   - Prune unused named volumes too (`docker volume prune -a`)
   - Remove all stopped containers, and stop or restart all running ones (optionally only those matching the current filter)
   - System-wide prune of containers, images, networks and build cache in one step (`docker system prune`), with build cache shown in the disk summary
5. ✅ Done: security scanning: scan images for known CVEs with an external scanner (Trivy or Grype, whichever is on PATH), show severity counts as a column in the Images tab, and a per-image findings view. None is installed yet, so dockboard should say how to install one instead of failing
