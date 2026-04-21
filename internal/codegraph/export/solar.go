package export

import (
	"aizen/internal/codegraph/graph"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type solarModule struct {
	Name         string   `json:"name"`
	FileCount    int      `json:"fileCount"`
	InternalDeps []string `json:"internalDeps"`
	ExternalDeps []string `json:"externalDeps"`
	Files        []string `json:"files"`
	X            float64  `json:"x"`
	Y            float64  `json:"y"`
	Radius       float64  `json:"radius"`
	Orbit        float64  `json:"orbit"`
	Color        string   `json:"color"`
}

type solarExternal struct {
	Name   string  `json:"name"`
	Weight int     `json:"weight"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

type solarView struct {
	RepoName      string          `json:"repoName"`
	ModuleCount   int             `json:"moduleCount"`
	FileCount     int             `json:"fileCount"`
	ExternalCount int             `json:"externalCount"`
	Modules       []solarModule   `json:"modules"`
	ExternalDeps  []solarExternal `json:"externalDeps"`
}

func SolarSystem(g *graph.Graph, basePath string) {
	view := buildSolarView(g, filepath.Base(g.RepoRoot))
	data, err := json.Marshal(view)
	if err != nil {
		return
	}

	html := strings.ReplaceAll(solarTemplate, "__GRAPH_DATA__", string(data))
	outputPath := filepath.Join(basePath, "solar_system.html")
	_ = os.WriteFile(outputPath, []byte(html), 0o644)
}

func buildSolarView(g *graph.Graph, repoName string) solarView {
	moduleSummaries := buildModuleSummaries(g)
	moduleNames := sortedModuleNames(moduleSummaries)

	moduleColors := []string{
		"#ffb703", "#fb8500", "#8ecae6", "#219ebc", "#90be6d",
		"#f94144", "#577590", "#f9844a", "#43aa8b", "#f9c74f",
	}

	view := solarView{
		RepoName:      repoName,
		ModuleCount:   len(moduleNames),
		FileCount:     countFileNodes(g),
		ExternalCount: countExternalNodes(g),
	}

	nodeByID := make(map[string]graph.Node, len(g.Nodes))
	externalWeights := map[string]int{}
	for _, node := range g.Nodes {
		nodeByID[node.ID] = node
	}

	for _, edge := range g.Edges {
		if edge.Type == "depends_on_external" {
			if target, ok := nodeByID[edge.To]; ok {
				externalWeights[target.Name] += edge.Weight
			}
		}
	}

	moduleCount := len(moduleNames)
	if moduleCount == 0 {
		moduleCount = 1
	}

	for i, name := range moduleNames {
		summary := moduleSummaries[name]
		angle := (2 * math.Pi * float64(i)) / float64(moduleCount)
		orbit := 220 + (float64(i%4) * 95)
		radius := 22 + math.Min(36, float64(len(summary.Files))*1.4)

		view.Modules = append(view.Modules, solarModule{
			Name:         name,
			FileCount:    len(summary.Files),
			InternalDeps: summary.InternalDeps,
			ExternalDeps: summary.ExternalDeps,
			Files:        summary.Files,
			X:            math.Cos(angle) * orbit,
			Y:            math.Sin(angle) * orbit,
			Radius:       radius,
			Orbit:        orbit,
			Color:        moduleColors[i%len(moduleColors)],
		})
	}

	externalNames := make([]string, 0, len(externalWeights))
	for name := range externalWeights {
		externalNames = append(externalNames, name)
	}
	sort.Strings(externalNames)

	externalCount := len(externalNames)
	if externalCount == 0 {
		externalCount = 1
	}

	for i, name := range externalNames {
		angle := (2 * math.Pi * float64(i)) / float64(externalCount)
		orbit := 520 + float64((i%5)*22)
		view.ExternalDeps = append(view.ExternalDeps, solarExternal{
			Name:   name,
			Weight: externalWeights[name],
			X:      math.Cos(angle) * orbit,
			Y:      math.Sin(angle) * orbit,
		})
	}

	return view
}

func countFileNodes(g *graph.Graph) int {
	total := 0
	for _, node := range g.Nodes {
		if node.Type == "file" {
			total++
		}
	}
	return total
}

func countExternalNodes(g *graph.Graph) int {
	total := 0
	for _, node := range g.Nodes {
		if node.Type == "external" {
			total++
		}
	}
	return total
}

const solarTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Codegraph Solar System</title>
  <style>
    :root {
      --bg: #06111f;
      --bg2: #0d1b2a;
      --panel: rgba(8, 17, 31, 0.82);
      --text: #edf6f9;
      --muted: #9bb3c9;
      --line: rgba(173, 216, 255, 0.14);
      --accent: #ffb703;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: "IBM Plex Sans", "Segoe UI", sans-serif;
      color: var(--text);
      background:
        radial-gradient(circle at 20% 20%, rgba(33, 158, 188, 0.18), transparent 28%),
        radial-gradient(circle at 80% 10%, rgba(255, 183, 3, 0.18), transparent 22%),
        radial-gradient(circle at 50% 80%, rgba(144, 190, 109, 0.12), transparent 26%),
        linear-gradient(180deg, var(--bg), var(--bg2));
      min-height: 100vh;
      overflow: hidden;
    }
    .stars, .stars::before, .stars::after {
      position: fixed;
      inset: 0;
      content: "";
      background-image:
        radial-gradient(2px 2px at 20px 30px, rgba(255,255,255,0.9), transparent),
        radial-gradient(1px 1px at 110px 80px, rgba(255,255,255,0.6), transparent),
        radial-gradient(1.5px 1.5px at 220px 160px, rgba(142,202,230,0.75), transparent),
        radial-gradient(1px 1px at 320px 240px, rgba(255,183,3,0.8), transparent);
      background-size: 360px 360px;
      opacity: 0.55;
      pointer-events: none;
    }
    .stars::before { transform: scale(1.25); opacity: 0.38; }
    .stars::after { transform: scale(1.6); opacity: 0.22; }
    .layout {
      position: relative;
      display: grid;
      grid-template-columns: minmax(260px, 360px) 1fr;
      min-height: 100vh;
    }
    .panel {
      position: relative;
      z-index: 3;
      padding: 24px 22px;
      background: linear-gradient(180deg, rgba(9, 19, 33, 0.92), rgba(8, 17, 31, 0.72));
      backdrop-filter: blur(14px);
      border-right: 1px solid rgba(255,255,255,0.06);
      overflow: auto;
    }
    h1 {
      margin: 0 0 8px;
      font-size: clamp(28px, 3vw, 38px);
      line-height: 1;
      letter-spacing: -0.03em;
    }
    .subtitle {
      color: var(--muted);
      margin: 0 0 18px;
      line-height: 1.45;
    }
    .stats {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 10px;
      margin: 18px 0 22px;
    }
    .stat {
      background: rgba(255,255,255,0.04);
      border: 1px solid rgba(255,255,255,0.08);
      border-radius: 16px;
      padding: 12px;
    }
    .stat strong {
      display: block;
      font-size: 22px;
      margin-bottom: 4px;
    }
    .label {
      font-size: 12px;
      letter-spacing: 0.08em;
      text-transform: uppercase;
      color: var(--muted);
    }
    .details {
      margin-top: 18px;
      padding: 16px;
      border-radius: 18px;
      background: rgba(255,255,255,0.04);
      border: 1px solid rgba(255,255,255,0.08);
    }
    .details h2 {
      margin: 0 0 10px;
      font-size: 20px;
    }
    .details p {
      margin: 0 0 10px;
      color: var(--muted);
      line-height: 1.5;
    }
    .chip-list {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 12px;
    }
    .chip {
      font-size: 12px;
      color: var(--text);
      padding: 7px 10px;
      border-radius: 999px;
      background: rgba(255,255,255,0.06);
      border: 1px solid rgba(255,255,255,0.08);
    }
    .hint {
      margin-top: 18px;
      font-size: 13px;
      color: var(--muted);
      line-height: 1.5;
    }
    .scene {
      position: relative;
      overflow: auto;
    }
    .viewport {
      position: relative;
      width: 1600px;
      height: 1200px;
      margin: 0 auto;
    }
    .orbit {
      position: absolute;
      left: 50%;
      top: 50%;
      transform: translate(-50%, -50%);
      border: 1px dashed var(--line);
      border-radius: 999px;
      pointer-events: none;
    }
    .belt {
      border-style: dotted;
      opacity: 0.55;
    }
    .sun {
      position: absolute;
      left: 50%;
      top: 50%;
      width: 130px;
      height: 130px;
      transform: translate(-50%, -50%);
      border-radius: 50%;
      background:
        radial-gradient(circle at 35% 35%, #fff6bf, #ffd166 28%, #fb8500 65%, rgba(251,133,0,0.28) 100%);
      box-shadow:
        0 0 22px rgba(255,183,3,0.9),
        0 0 90px rgba(251,133,0,0.5),
        0 0 160px rgba(251,133,0,0.22);
      display: grid;
      place-items: center;
      text-align: center;
      padding: 16px;
      z-index: 2;
    }
    .sun strong {
      display: block;
      font-size: 16px;
      line-height: 1.15;
      text-shadow: 0 1px 12px rgba(0,0,0,0.35);
    }
    .sun span {
      font-size: 12px;
      color: rgba(6, 17, 31, 0.78);
      font-weight: 700;
      letter-spacing: 0.08em;
      text-transform: uppercase;
    }
    .planet {
      position: absolute;
      left: 50%;
      top: 50%;
      transform: translate(-50%, -50%);
      border-radius: 50%;
      display: grid;
      place-items: center;
      color: white;
      font-weight: 700;
      cursor: pointer;
      box-shadow: 0 12px 28px rgba(0,0,0,0.25);
      transition: transform 180ms ease, box-shadow 180ms ease, filter 180ms ease;
      z-index: 2;
    }
    .planet:hover, .planet.active {
      transform: translate(-50%, -50%) scale(1.08);
      box-shadow: 0 16px 34px rgba(0,0,0,0.36), 0 0 0 3px rgba(255,255,255,0.14);
      filter: saturate(1.2);
    }
    .planet-label {
      position: absolute;
      top: calc(100% + 10px);
      left: 50%;
      transform: translateX(-50%);
      white-space: nowrap;
      font-size: 12px;
      color: var(--text);
      background: rgba(7, 14, 26, 0.78);
      padding: 5px 9px;
      border-radius: 999px;
      border: 1px solid rgba(255,255,255,0.08);
      pointer-events: none;
    }
    .moon {
      position: absolute;
      left: 50%;
      top: 50%;
      width: 8px;
      height: 8px;
      transform: translate(-50%, -50%);
      border-radius: 50%;
      background: rgba(237, 246, 249, 0.86);
      box-shadow: 0 0 0 2px rgba(255,255,255,0.04);
      opacity: 0.82;
      transition: opacity 180ms ease, transform 180ms ease;
      z-index: 1;
    }
    .moon.hidden {
      opacity: 0.12;
    }
    .moon:hover {
      opacity: 1;
      transform: translate(-50%, -50%) scale(1.8);
    }
    .moon-label {
      position: absolute;
      top: 12px;
      left: 12px;
      font-size: 11px;
      color: var(--muted);
      white-space: nowrap;
      opacity: 0;
      transition: opacity 180ms ease;
      pointer-events: none;
    }
    .moon:hover .moon-label,
    .planet.active .moon-label {
      opacity: 1;
    }
    .asteroid {
      position: absolute;
      left: 50%;
      top: 50%;
      width: 6px;
      height: 6px;
      transform: translate(-50%, -50%);
      border-radius: 50%;
      background: rgba(155, 179, 201, 0.82);
      z-index: 1;
    }
    .asteroid:hover {
      background: #f9c74f;
      transform: translate(-50%, -50%) scale(1.8);
    }
    .asteroid-label {
      position: absolute;
      top: 10px;
      left: 10px;
      font-size: 10px;
      color: var(--muted);
      white-space: nowrap;
      opacity: 0;
      transition: opacity 180ms ease;
    }
    .asteroid:hover .asteroid-label {
      opacity: 1;
    }
    @media (max-width: 960px) {
      body { overflow: auto; }
      .layout { grid-template-columns: 1fr; }
      .panel { border-right: 0; border-bottom: 1px solid rgba(255,255,255,0.06); }
      .viewport { width: 1200px; height: 1100px; }
    }
  </style>
</head>
<body>
  <div class="stars"></div>
  <div class="layout">
    <aside class="panel">
      <h1 id="repo-name"></h1>
      <p class="subtitle">A layered codegraph presented like a solar system. The repo core sits at the center, modules orbit as planets, files orbit their module, and external packages drift as an outer belt.</p>
      <section class="stats">
        <div class="stat"><strong id="stat-modules">0</strong><span class="label">Modules</span></div>
        <div class="stat"><strong id="stat-files">0</strong><span class="label">Files</span></div>
        <div class="stat"><strong id="stat-external">0</strong><span class="label">External</span></div>
      </section>
      <section class="details">
        <h2 id="focus-title">System Core</h2>
        <p id="focus-copy">Select a planet to inspect its files, dependencies, and role in the wider codebase.</p>
        <div class="chip-list" id="focus-chips"></div>
      </section>
      <p class="hint">Use this view for orientation first, not precision. Start at the center, choose a planet, then read the linked markdown notes for details.</p>
    </aside>
    <main class="scene">
      <div class="viewport" id="viewport">
        <div class="sun"><div><strong id="sun-title"></strong><span>System Core</span></div></div>
      </div>
    </main>
  </div>
  <script id="graph-data" type="application/json">__GRAPH_DATA__</script>
  <script>
    const data = JSON.parse(document.getElementById("graph-data").textContent);
    const viewport = document.getElementById("viewport");
    const repoName = document.getElementById("repo-name");
    const sunTitle = document.getElementById("sun-title");
    const statModules = document.getElementById("stat-modules");
    const statFiles = document.getElementById("stat-files");
    const statExternal = document.getElementById("stat-external");
    const focusTitle = document.getElementById("focus-title");
    const focusCopy = document.getElementById("focus-copy");
    const focusChips = document.getElementById("focus-chips");

    repoName.textContent = data.repoName;
    sunTitle.textContent = data.repoName;
    statModules.textContent = data.moduleCount;
    statFiles.textContent = data.fileCount;
    statExternal.textContent = data.externalCount;

    const centerX = viewport.clientWidth / 2;
    const centerY = viewport.clientHeight / 2;

    const uniqueOrbits = [...new Set(data.modules.map((m) => Math.round(m.orbit)))].sort((a, b) => a - b);
    uniqueOrbits.forEach((orbit) => {
      const ring = document.createElement("div");
      ring.className = "orbit";
      ring.style.width = orbit * 2 + "px";
      ring.style.height = orbit * 2 + "px";
      viewport.appendChild(ring);
    });

    const belt = document.createElement("div");
    belt.className = "orbit belt";
    belt.style.width = "1100px";
    belt.style.height = "1100px";
    viewport.appendChild(belt);

    function setFocus(title, copy, chips) {
      focusTitle.textContent = title;
      focusCopy.textContent = copy;
      focusChips.innerHTML = "";
      chips.forEach((label) => {
        const chip = document.createElement("span");
        chip.className = "chip";
        chip.textContent = label;
        focusChips.appendChild(chip);
      });
    }

    const planetEls = [];

    data.modules.forEach((module, moduleIndex) => {
      const planet = document.createElement("button");
      planet.className = "planet";
      planet.style.left = centerX + module.x + "px";
      planet.style.top = centerY + module.y + "px";
      planet.style.width = module.radius * 2 + "px";
      planet.style.height = module.radius * 2 + "px";
      planet.style.background = "radial-gradient(circle at 30% 30%, rgba(255,255,255,0.9), " + module.color + " 35%, rgba(3,7,18,0.8) 100%)";
      planet.innerHTML = '<span class="planet-label">' + module.name + '</span>';
      viewport.appendChild(planet);
      planetEls.push({ module, el: planet });

      const fileCount = Math.max(module.files.length, 1);
      module.files.forEach((file, fileIndex) => {
        const moon = document.createElement("div");
        moon.className = "moon";
        const angle = (Math.PI * 2 * fileIndex) / fileCount + (moduleIndex * 0.24);
        const orbit = module.radius + 28 + (fileIndex % 3) * 14;
        moon.style.left = centerX + module.x + Math.cos(angle) * orbit + "px";
        moon.style.top = centerY + module.y + Math.sin(angle) * orbit + "px";
        moon.innerHTML = '<span class="moon-label">' + file + '</span>';
        viewport.appendChild(moon);
        planet._moons = planet._moons || [];
        planet._moons.push(moon);
      });

      planet.addEventListener("mouseenter", () => {
        planetEls.forEach(({ el }) => el.classList.toggle("active", el === planet));
        planetEls.forEach(({ el }) => {
          (el._moons || []).forEach((moon) => moon.classList.toggle("hidden", el !== planet));
        });
        setFocus(
          module.name,
          module.fileCount + " files orbit this module. Internal links show where this area talks to the rest of the codebase.",
          [
            module.fileCount + " files",
            ...module.internalDeps.slice(0, 4),
            ...module.externalDeps.slice(0, 3),
          ]
        );
      });

      planet.addEventListener("mouseleave", () => {
        planet.classList.remove("active");
        planetEls.forEach(({ el }) => (el._moons || []).forEach((moon) => moon.classList.remove("hidden")));
        setFocus(
          "System Core",
          "Select a planet to inspect its files, dependencies, and role in the wider codebase.",
          ["Modules orbit by derived folder boundaries", "Files appear as moons", "External packages form the outer belt"]
        );
      });
    });

    data.externalDeps.forEach((dep) => {
      const rock = document.createElement("div");
      rock.className = "asteroid";
      rock.style.left = centerX + dep.x + "px";
      rock.style.top = centerY + dep.y + "px";
      rock.innerHTML = '<span class="asteroid-label">' + dep.name + ' (' + dep.weight + ')</span>';
      viewport.appendChild(rock);
    });

    setFocus(
      "System Core",
      "Select a planet to inspect its files, dependencies, and role in the wider codebase.",
      ["Modules orbit by derived folder boundaries", "Files appear as moons", "External packages form the outer belt"]
    );
  </script>
</body>
</html>
`
