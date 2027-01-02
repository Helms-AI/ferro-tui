package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestOpenBesideDashboard(t *testing.T) {
	for _, side := range []string{"to the left of", "beside", "above", "below"} {
		t.Run(side, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.layout.divide("row", "status")
			chat, other := w.layout.A.local(), w.layout.B.local()
			w.paint(composerScreen(t, 200, 50))
			request := "Open dashboard Quality " + side + " Chat"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			if w.pointer.dock == nil || !w.localDashboardRequest(request) {
				t.Fatal("missing placement preview", w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.layout.B.state != other || w.active().state != chat || len(w.layout.leaves()) != 3 {
				t.Fatal("existing pane lost", w.notice)
			}
			idx := 1
			if side == "above" || side == "to the left of" {
				idx = 0
			}
			if w.layout.leaves()[idx].Mod != e.ID || (w.layout.A.Split == "column") != (side == "above" || side == "below") {
				t.Fatal("incorrect placement")
			}
			w.draft.set("Undo the last Chat move")
			keyboard(w, tcell.KeyEnter)
			if w.layout.A.state != chat || w.layout.B.state != other || w.layoutEdited {
				t.Fatal("undo lost original layout")
			}
		})
	}
}
