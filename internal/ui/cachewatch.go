package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// The settings panel shows how much room each kind of download takes in the
// cache. Those sizes change while it's open: gx keeps the picture it fetched,
// gX a picture per card, gv a set's text, and the weekly downloads land
// behind. So a message that may have written into the cache walks it again
// for every settings panel on screen — at most once per cacheWalkGap, since
// gX brings a picture every few tenths of a second and a walk reads every
// file's size. A change inside the gap is caught by a walk at its end.

// cacheWalkGap is the least time between two walks of the cache.
const cacheWalkGap = 400 * time.Millisecond

// cacheWalkMsg is the walk put off to the end of the gap.
type cacheWalkMsg struct{}

// writesCache reports whether a message may come from something that put a
// file in the cache.
func writesCache(msg tea.Msg) bool {
	switch msg.(type) {
	case imageMsg, pictureMsg, prefetchMsg, printingsMsg, printingsRefreshedMsg, setTextMsg,
		rulingsMsg, rulingsLoadedMsg, taggerMsg, catalogMsg, cardStoreMsg, tokensMsg,
		rulesSyncedMsg, rulesLoadedMsg:
		return true
	}
	return false
}

// settingsPanels is every settings panel on screen.
func (m *Model) settingsPanels() []*settingsView {
	var out []*settingsView
	for _, p := range m.ws.panels {
		if v, ok := p.top().(*settingsView); ok {
			out = append(out, v)
		}
	}
	return out
}

// cacheChanged walks the cache again for the settings panels on screen, now
// or, inside the gap since the last walk, at its end.
func (m *Model) cacheChanged() tea.Cmd {
	if len(m.settingsPanels()) == 0 {
		return nil
	}
	wait := cacheWalkGap - time.Since(m.cacheWalkAt)
	if wait <= 0 {
		m.walkCache()
		return nil
	}
	if m.cacheWalkDue {
		return nil
	}
	m.cacheWalkDue = true
	return tea.Tick(wait, func(time.Time) tea.Msg { return cacheWalkMsg{} })
}

// walkCache reads the cache's sizes afresh into every settings panel.
func (m *Model) walkCache() {
	m.cacheWalkDue = false
	m.cacheWalkAt = time.Now()
	for _, v := range m.settingsPanels() {
		v.refresh()
	}
}
