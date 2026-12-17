package agent

import (
	"slices"

	"github.com/yetone/magpie/internal/agentplug"
)

// pluggedKnown are the clients plugins add that are known only by their
// User-Agent (agentplug.Desc.KnownOnly): as magpie's own such clients are
// (others), they are in Clients, drawn with their picture on the Routing
// and Usage pages, and no row on the Agents page, as magpie writes
// nothing for them (#10351). They are not among All: `magpie ls`, the
// Library and the wiring have no agent of theirs to show or touch. One
// whose id is one of taken's is left out; its error is said where every
// list of agents is made (pluggedAgents, PluginErrors).
func pluggedKnown(taken []*Agent) []*Agent {
	list, _ := agentplug.List()
	if len(list) == 0 {
		return nil
	}
	ids := make(map[string]bool, len(taken))
	for _, a := range taken {
		ids[a.ID] = true
		for _, al := range a.Aliases {
			ids[al] = true
		}
	}
	var out []*Agent
	for _, p := range list {
		if !p.Desc.KnownOnly() || ids[p.Desc.ID] {
			continue
		}
		out = append(out, knownClient(p))
	}
	return out
}

// knownClient is the client a plugin adds that is known only by its
// User-Agent: its id, name, picture and what its User-Agent begins with,
// as an entry of others, with its own about and its package.json's.
func knownClient(p *agentplug.Agent) *Agent {
	d := p.Desc
	website, desc, descs := d.Website, d.Description, d.Descriptions
	if website == "" {
		website = d.PkgWebsite
	}
	if desc == "" {
		desc = d.PkgDescription
	}
	if len(descs) == 0 {
		descs = d.PkgDescriptions
	}
	return &Agent{
		ID: d.ID, Name: d.Name, Icon: pluggedIcon(p), UA: d.UA,
		Aliases:      slices.Clone(d.Aliases),
		Plugin:       p.Spec,
		Website:      website,
		Description:  desc,
		Descriptions: descs,
	}
}
