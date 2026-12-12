// Command screenshot renders dashy against made-up demo containers and
// writes the screen as an SVG for the README. It never talks to Docker.
//
//	go run ./internal/tools/screenshot          # docs/screenshot.svg
//	go run ./internal/tools/screenshot -all     # plus docs/themes/<name>.svg
package main

import (
	"flag"
	"fmt"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui"
)

const (
	cols, rows = 124, 26
	samples    = 50
)

func main() {
	out := flag.String("o", "docs/screenshot.svg", "output SVG path")
	themeName := flag.String("theme", theme.Default, "theme to render")
	all := flag.Bool("all", false, "also render every theme into docs/themes/")
	flag.Parse()

	render(*themeName, *out)
	if *all {
		if err := os.MkdirAll("docs/themes", 0o755); err != nil {
			fail(err)
		}
		for _, name := range theme.Names() {
			render(name, filepath.Join("docs/themes", name+".svg"))
		}
	}
}

func render(themeName, out string) {
	th, err := theme.Get(themeName)
	if err != nil {
		fail(err)
	}
	screen, err := capture(th)
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(out, []byte(toSVG(screen, th)), 0o644); err != nil {
		fail(err)
	}
	fmt.Println("wrote", out)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "screenshot:", err)
	os.Exit(1)
}

type demoContainer struct {
	docker.Container
	cpuBase, cpuSwing float64 // percent
	memMB             float64
}

func compose(service string) docker.Compose {
	return docker.Compose{Project: "shop", Service: service, WorkingDir: "/srv/shop",
		ConfigFiles: []string{"/srv/shop/compose.yaml"}}
}

// demo is a fictional online shop stack plus two standalone containers.
var demo = []demoContainer{
	{docker.Container{ID: "c1", Name: "shop-api-1", Image: "acme/shop-api:2.3", State: "running",
		Status: "Up 3 hours (healthy)", Ports: "3000", Compose: compose("api")}, 18, 14, 182},
	{docker.Container{ID: "c2", Name: "shop-cache-1", Image: "redis:7.4", State: "running",
		Status: "Up 3 hours", Ports: "6379", Compose: compose("cache")}, 1.5, 1, 24},
	{docker.Container{ID: "c3", Name: "shop-db-1", Image: "postgres:17", State: "running",
		Status: "Up 3 hours (healthy)", Ports: "5432", Compose: compose("db")}, 6, 5, 410},
	{docker.Container{ID: "c4", Name: "shop-web-1", Image: "nginx:1.27", State: "running",
		Status: "Up 3 hours", Ports: "8080→80", Compose: compose("web")}, 3, 2, 12},
	{docker.Container{ID: "c5", Name: "shop-worker-1", Image: "acme/shop-worker:2.3", State: "running",
		Status: "Up 3 hours", Compose: compose("worker")}, 35, 30, 96},
	{docker.Container{ID: "c6", Name: "grafana", Image: "grafana/grafana:11.4", State: "running",
		Status: "Up 2 days", Ports: "3001→3000"}, 0.8, 0.5, 88},
	{docker.Container{ID: "c7", Name: "docs-preview", Image: "acme/docs:latest", State: "exited",
		Status: "Exited (0) 2 hours ago"}, 0, 0, 0},
}

// capture runs the real app headless on demo data and returns its screen.
func capture(th theme.Theme) (string, error) {
	fake := dockertest.New()
	fake.Version = "29.1.0"
	for _, d := range demo {
		fake.Items = append(fake.Items, d.Container)
		if d.State != "running" {
			continue
		}
		feed := make(chan docker.Stats, samples)
		for i := range samples {
			t := float64(i)
			cpu := d.cpuBase + d.cpuSwing*math.Sin(t/4+float64(len(d.Name))) + d.cpuSwing*0.3*math.Sin(t*1.7)
			mem := d.memMB * (1 + 0.04*math.Sin(t/6))
			feed <- docker.Stats{CPUPercent: math.Max(cpu, 0.1), MemUsage: uint64(mem * (1 << 20)), MemLimit: 8 << 30}
		}
		fake.StatsFeeds[d.ID] = feed
	}

	in, _ := io.Pipe()
	p := tea.NewProgram(ui.NewApp(th, fake),
		tea.WithInput(in), tea.WithOutput(io.Discard), tea.WithWindowSize(cols, rows),
		tea.WithColorProfile(colorprofile.TrueColor), tea.WithoutSignalHandler())
	go func() {
		time.Sleep(500 * time.Millisecond) // load the list and open the stats streams
		p.Send(tea.KeyPressMsg{Code: 'j', Text: "j"})
		time.Sleep(1500 * time.Millisecond) // drain the samples
		p.Quit()
	}()
	m, err := p.Run()
	if err != nil {
		return "", err
	}
	return m.View().Content, nil
}

const (
	cellW, cellH = 8.4, 18.0
	pad          = 20.0
	barH         = 30.0
)

// toSVG draws the screen cell by cell, merging runs of equal style.
func toSVG(screen string, th theme.Theme) string {
	canvas := lipgloss.NewCanvas(cols, rows)
	canvas.Compose(lipgloss.NewLayer(screen))

	bg := th.Palette.Background
	width := pad*2 + cellW*cols
	height := barH + pad + cellH*rows + pad

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n", width, height, width, height)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" rx="10" fill="%s"/>`+"\n", hex(bg))
	for i, c := range []string{"#FF5F57", "#FEBC2E", "#28C840"} {
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="6" fill="%s"/>`+"\n", pad+float64(i)*20, barH/2+4, c)
	}
	b.WriteString(`<g font-family="'JetBrains Mono','DejaVu Sans Mono',Menlo,Consolas,monospace" font-size="14">` + "\n")

	for y := range rows {
		top := barH + pad + float64(y)*cellH
		for x := 0; x < cols; {
			cell := canvas.CellAt(x, y)
			style := cellStyle(cell)
			if eighths, ok := blockHeight(content(cell)); ok {
				// Draw chart blocks as rectangles: font glyphs leave gaps
				// between rows.
				fg := th.Palette.Text
				if style.Fg != nil {
					fg = style.Fg
				}
				left := pad + float64(x)*cellW
				if style.Bg != nil {
					fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n", left, top, cellW+0.2, cellH, hex(style.Bg))
				}
				h := cellH * float64(eighths) / 8
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n",
					left, top+cellH-h, cellW+0.2, h+0.2, hex(fg))
				x++
				continue
			}
			run := x
			var text strings.Builder
			for run < cols {
				c := canvas.CellAt(run, y)
				if c != nil && c.Width == 0 {
					run++
					continue // continuation of a wide character
				}
				if _, isBlock := blockHeight(content(c)); isBlock {
					break
				}
				if cs := cellStyle(c); !cs.Equal(&style) {
					break
				}
				text.WriteString(content(c))
				run++
			}
			left := pad + float64(x)*cellW
			n := float64(run - x)
			if style.Bg != nil {
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n", left, top, n*cellW, cellH, hex(style.Bg))
			}
			if s := text.String(); strings.TrimSpace(s) != "" {
				fg := th.Palette.Text
				if style.Fg != nil {
					fg = style.Fg
				}
				weight := ""
				if style.Attrs&uv.AttrBold != 0 {
					weight = ` font-weight="bold"`
				}
				deco := ""
				if style.Underline != 0 {
					deco = ` text-decoration="underline"`
				}
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s"%s%s textLength="%.1f" lengthAdjust="spacingAndGlyphs" xml:space="preserve">%s</text>`+"\n",
					left, top+cellH*0.75, hex(fg), weight, deco, n*cellW, escape(s))
			}
			x = run
		}
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

// blockHeight returns how many eighths of a cell a lower block element fills.
func blockHeight(s string) (int, bool) {
	i := strings.Index("▁▂▃▄▅▆▇█", s)
	if s == "" || i < 0 {
		return 0, false
	}
	return i/len("▁") + 1, true
}

func cellStyle(c *uv.Cell) uv.Style {
	if c == nil {
		return uv.Style{}
	}
	return c.Style
}

func content(c *uv.Cell) string {
	if c == nil || c.Content == "" {
		return " "
	}
	return c.Content
}

func hex(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
