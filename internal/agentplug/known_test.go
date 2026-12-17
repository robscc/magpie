package agentplug

import (
	"slices"
	"strings"
	"testing"
)

// A client a plugin knows only by its User-Agent (Ginno keeps its
// providers in a settings file of its own, robscc/ginno) says ua and icon
// and no config: it compiles with nothing magpie writes, its User-Agent
// prefixes lower-cased, and its name its id when it says none (#10351).
func TestKnownClientCompiles(t *testing.T) {
	a, err := compileSrc(t, `export const agent = { id: "ginno", name: "Ginno", ua: ["Ginno", " ginno-desktop "], icon: "https://ginno.dev/logo.svg", aliases: ["ginno-desktop"], website: "https://ginno.dev", description: "A desktop agent app" };`)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Desc.KnownOnly() || a.Desc.Config != "" || a.Desc.Format != "" || a.Desc.Model != "" {
		t.Fatalf("desc: %+v", a.Desc)
	}
	if !slices.Equal(a.Desc.UA, []string{"ginno", "ginno-desktop"}) || a.Desc.Name != "Ginno" || a.Desc.Icon != "https://ginno.dev/logo.svg" || !slices.Equal(a.Desc.Aliases, []string{"ginno-desktop"}) || a.Desc.Website != "https://ginno.dev" {
		t.Fatalf("desc: %+v", a.Desc)
	}
	if a.has || a.hasOwn {
		t.Fatal("a known client has connect or own")
	}
	// no name: its id; no icon: the plugin market's picture, else magpie's
	// glyph (agent.pluggedIcon)
	b, err := compileSrc(t, `export const agent = { id: "ginno", ua: ["ginno"] };`)
	if err != nil || !b.Desc.KnownOnly() || b.Desc.Name != "ginno" || b.Desc.Icon != "" {
		t.Fatalf("bare: %+v %v", b.Desc, err)
	}
}

// What a client known only by its User-Agent may say: ua and icon, with
// the about and aliases any agent has. A field for an agent magpie wires
// is refused, as there is no file to wire it to, and so is connect and
// own, which would never be called; an icon that isn't a picture a plugin
// gives (a bundled icon's name, a path in the plugin) is refused, as the
// page would draw the cube where the plugin meant its logo.
func TestKnownClientRefused(t *testing.T) {
	known := func(rest string) string {
		return `export const agent = { id: "ginno", ua: ["ginno"], ` + rest + ` };`
	}
	bad := map[string]string{
		known(`model: "model"`):                                     "agent.model",
		known(`prefix: "openai/"`):                                  "agent.prefix",
		known(`bin: "ginno"`):                                       "agent.bin",
		known(`format: "json"`):                                     "agent.format",
		known(`startup: { config: "~/.g/s.json", model: "m" }`):     "agent.startup",
		known(`launch: { model: "-m" }`):                            "agent.launch",
		known(`base: "~/.g/settings.json"`):                         "agent.base",
		known(`merge: ["models"]`):                                  "agent.merge",
		known(`settings: [{ key: "x", label: "X", type: "text" }]`): "agent.settings",
		known(`effort: true`):                                       "agent.effort",
		known(`wsl: true`):                                          "agent.wsl",
		known(`library: { instructions: "~/.g/AGENTS.md" }`):        "agent.library",
		known(`icon: "ginno-color"`):                                "agent.icon",
		known(`icon: "./logo.svg"`):                                 "agent.icon",
		known(`icon: "http://ginno.dev/logo.svg"`):                  "agent.icon",
		// every field it should not have said is named
		known(`model: "model", launch: { model: "-m" }`): "agent.model, agent.launch",
		// no User-Agent at all: known by nothing
		`export const agent = { id: "ginno" };`:                "say agent.ua",
		`export const agent = { id: "ginno", ua: [" ", ""] };`: "say agent.ua",
		// connect and own would never be called
		`export const agent = { id: "ginno", ua: ["ginno"] };
export function connect({ gateway }) { return { base: gateway.v1 }; }`: "never called",
		`export const agent = { id: "ginno", ua: ["ginno"] };
export function own({ config }) { return []; }`: "never called",
	}
	for src, want := range bad {
		_, err := compileSrc(t, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", src, err, want)
		}
	}
	// each says it is the known client's lack of a config
	for _, src := range []string{known(`model: "model"`), `export const agent = { id: "ginno" };`} {
		if _, err := compileSrc(t, src); err == nil || !strings.Contains(err.Error(), "with no agent.config") {
			t.Errorf("%s: %v, want it said that agent.config is missing", src, err)
		}
	}
	// an agent with a config is wired as before: with neither a model key
	// nor a connect, it is refused as it was
	_, err := compileSrc(t, `export const agent = { id: "lx", config: "~/.lx.json" };`)
	if err == nil || !strings.Contains(err.Error(), "agent.model names no key") {
		t.Errorf("a config agent with nothing to write: %v", err)
	}
	if a, err := compileSrc(t, `export const agent = { id: "lx", config: "~/.lx.json", model: "model" };`); err != nil || a.Desc.KnownOnly() {
		t.Errorf("a config agent: %v", err)
	}
}

// A blank ua would begin every User-Agent there is (usage.AgentOf's
// prefix match), naming every unknown client the plugin's: it is dropped.
func TestBlankUADropped(t *testing.T) {
	a, err := compileSrc(t, `export const agent = { id: "lx", config: "~/.lx.json", model: "model", ua: ["LX", " ", ""] };`)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(a.Desc.UA, []string{"lx"}) {
		t.Fatalf("ua: %q", a.Desc.UA)
	}
}
