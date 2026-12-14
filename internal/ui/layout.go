package ui

import "github.com/charmbracelet/bubbles/table"

// moveTable applies the shared list navigation keys. It reports whether the
// key was used.
func moveTable(t *table.Model, key string) bool {
	switch key {
	case "j", "down":
		t.MoveDown(1)
	case "k", "up":
		t.MoveUp(1)
	case "g", "home":
		t.GotoTop()
	case "G", "end":
		t.GotoBottom()
	case "ctrl+d", "pgdown":
		t.MoveDown(10)
	case "ctrl+u", "pgup":
		t.MoveUp(10)
	default:
		return false
	}
	return true
}

// splitPanels sizes a list panel and a detail panel. The panels stack
// vertically when the window is narrower than stackAt.
func splitPanels(w, h, listPercent, minList, minDetail, stackAt int) (listW, listH, detailW, detailH int, stacked bool) {
	if w < stackAt {
		listH = max(6, h*6/10)
		detailH = h - listH - 1
		if detailH < 5 {
			detailH = 5
			listH = h - detailH - 1
		}
		return w, max(4, listH), w, max(1, detailH), true
	}
	listW = max(w*listPercent/100, minList)
	detailW = w - listW - 1
	if detailW < minDetail {
		detailW = minDetail
		listW = w - detailW - 1
	}
	return listW, h, detailW, h, false
}
