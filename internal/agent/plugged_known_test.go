package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

// ginnoSrc is a client a plugin knows only by its User-Agent: Ginno keeps
// its providers in a settings file of its own and reaches the gateway as
// "ginno/<version>", so its agent export says ua and icon and no config
// (#10351).
const ginnoSrc = `
export const agent = { id: "ginno", name: "Ginno", ua: ["ginno"], icon: "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16'><circle cx='8' cy='8' r='7' fill='rebeccapurple'/></svg>", description: "A desktop agent app" };
`

// clientIn is the client id among as, nil for none.
func clientIn(as []*Agent, id string) *Agent {
	for _, a := range as {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// A client a plugin knows only by its User-Agent is among Clients, drawn
// with the picture the plugin gave, and the gateway names its requests by
// its User-Agent: on Routing and Usage it was the cube and "ginno", its
// raw id, as no entry of magpie's own knew it. It is no agent magpie
// wires: not among All, so not a row on the Agents page, in `magpie ls`
// or a target of the Library, and nothing is stashed or put back for it.
func TestPluggedKnownClient(t *testing.T) {
	home := pluggedHome(t, aiderSrc, ginnoSrc)
	spec := filepath.Join(home, "plugins", "pb")
	if errs := PluginErrors(); len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	c := clientIn(Clients(), "ginno")
	if c == nil {
		t.Fatalf("ginno isn't among the clients: %v", Clients())
	}
	if c.Name != "Ginno" || c.Plugin != spec || !slices.Equal(c.UA, []string{"ginno"}) || c.Description != "A desktop agent app" {
		t.Fatalf("client: %+v", c)
	}
	// the picture the plugin gave, kept as a provider's own is, which the
	// page loads from api/icons/ (app.js's icon())
	if !strings.HasPrefix(c.Icon, "file:") || !strings.HasSuffix(c.Icon, ".svg") {
		t.Fatalf("icon: %q", c.Icon)
	}
	if b, err := os.ReadFile(filepath.Join(provider.IconDir(), strings.TrimPrefix(c.Icon, "file:"))); err != nil || !strings.Contains(string(b), "rebeccapurple") {
		t.Fatalf("the picture isn't kept: %v %s", err, b)
	}
	// after magpie's own, and after the agents the plugins wire
	all := Clients()
	if slices.IndexFunc(all, func(a *Agent) bool { return a.ID == "ginno" }) < slices.IndexFunc(all, func(a *Agent) bool { return a.ID == "hindsight" }) ||
		slices.IndexFunc(all, func(a *Agent) bool { return a.ID == "ginno" }) < slices.IndexFunc(all, func(a *Agent) bool { return a.ID == "aider" }) {
		t.Fatalf("order: %v", all)
	}
	// the gateway names its requests by the User-Agent alone
	if usage.AgentOf("ginno/0.6.0") != "ginno" || usage.AgentName("ginno") != "Ginno" {
		t.Fatalf("UA: %q %q", usage.AgentOf("ginno/0.6.0"), usage.AgentName("ginno"))
	}
	// not an agent magpie wires
	if a := clientIn(All(), "ginno"); a != nil {
		t.Fatalf("ginno is among the agents: %+v", a)
	}
	if a := clientIn(AllKnown(), "ginno"); a != nil {
		t.Fatalf("ginno is among the agents known: %+v", a)
	}
	if a := clientIn(Detected(), "ginno"); a != nil {
		t.Fatalf("ginno is detected: %+v", a)
	}
	if _, err := Find("ginno"); err == nil {
		t.Fatal("ginno is found as an agent")
	}
	if id := PluginAgentOf(spec); id != "ginno" {
		t.Fatalf("PluginAgentOf: %q", id)
	}
	// nothing stashed for it, so nothing to unwire or put back
	if err := UnwirePlugin(spec); err != nil {
		t.Fatalf("unwire: %v", err)
	}
	if g, ok, err := RestoreGone("ginno"); err != nil || ok {
		t.Fatalf("RestoreGone: %+v %v %v", g, ok, err)
	}
	// the agent the other plugin wires is as it was
	a, err := Find("aider")
	if err != nil || a.Plugin == "" || !slices.ContainsFunc(Clients(), func(c *Agent) bool { return c.ID == "aider" && c.Plugin == a.Plugin }) {
		t.Fatalf("aider: %v", err)
	}
}

// A client a plugin knows only by its User-Agent can't take the place of
// one magpie knows already, by a built-in's or an other's id: that error
// is said where every plugin agent's is, and the client stays magpie's
// own. Two plugins can't know one client either.
func TestPluggedKnownClientRefused(t *testing.T) {
	home := pluggedHome(t,
		`export const agent = { id: "lobehub", ua: ["lobehub"], icon: "data:image/svg+xml;utf8,<svg/>" };`,
		`export const agent = { id: "codex", ua: ["codex"], icon: "data:image/svg+xml;utf8,<svg/>" };`,
		ginnoSrc,
		`export const agent = { id: "ginno", ua: ["ginno-2"] };`,
		`export const agent = { id: "boom", ua: ["boom"], model: "model" };`,
	)
	errs := PluginErrors()
	var all []string
	for _, e := range errs {
		all = append(all, e)
	}
	joined := strings.Join(all, "\n")
	if !strings.Contains(joined, `"lobehub" is magpie's own`) || !strings.Contains(joined, `"codex" is magpie's own`) ||
		!strings.Contains(joined, `agent id "ginno" is `) || !strings.Contains(joined, "agent.model") || len(errs) != 4 {
		t.Fatalf("errors: %v", errs)
	}
	// LobeHub and Codex stay magpie's own: no client of a plugin's took
	// their place
	clients := Clients()
	for _, id := range []string{"lobehub", "codex"} {
		if c := clientIn(clients, id); c == nil || c.Plugin != "" {
			t.Errorf("%s is not magpie's own: %+v", id, c)
		}
	}
	// the first plugin's ginno, the one with the picture, is the client;
	// the second's is refused
	var gins []*Agent
	for _, c := range clients {
		if c.ID == "ginno" {
			gins = append(gins, c)
		}
	}
	if len(gins) != 1 || gins[0].Plugin != filepath.Join(home, "plugins", "pc") || !slices.Equal(gins[0].UA, []string{"ginno"}) || !strings.HasPrefix(gins[0].Icon, "file:") {
		t.Fatalf("ginno: %+v", gins)
	}
}
