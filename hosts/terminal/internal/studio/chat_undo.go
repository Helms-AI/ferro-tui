package studio

import (
	"bytes"
	"encoding/json"
	"slices"
	"weak"
)

// Only the old split geometry is needed. Weak references distinguish
// identical panes without retaining private editors after a layout closes.
type chatMove struct {
	temporary, edited bool
	restore           []int
	name              string
	before            node
	after             []byte
	panes             []weak.Pointer[paneState]
	from, to          int
}

func recordChatMove(w *workspace, plan *dockPlan) *chatMove {
	after, err := json.Marshal(plan.root)
	if err != nil {
		return nil
	}
	move := &chatMove{temporary: plan.temporary, edited: w.layoutEdited, restore: plan.restore, name: w.name, before: w.layout.dockingTree(), after: after, from: w.focus, to: plan.focus}
	for _, n := range move.before.leaves() {
		*n = node{}
	}
	for _, n := range plan.root.leaves() {
		move.panes = append(move.panes, weak.Make(n.local()))
	}
	return move
}

func (m *chatMove) matches(w *workspace) bool {
	now, err := json.Marshal(w.layout)
	if err != nil || (m.temporary && w.name != "" || !m.temporary && w.name != m.name) || !bytes.Equal(now, m.after) {
		return false
	}
	for i, n := range w.layout.leaves() {
		if n.state == nil || m.panes[i].Value() != n.state {
			return false
		}
	}
	return true
}

func (w *workspace) undoChatMove() {
	move := w.lastChatMove
	if move == nil {
		w.notice = "No Chat move to undo"
		return
	}
	if w.active().Pane != "chat" || w.confirm != nil || w.menu != "" || w.pointer.dock != nil {
		w.notice = "Focus the Chat pane first"
		return
	}
	w.lastChatMove = nil
	if !move.matches(w) {
		w.notice = "Layout changed · Cannot undo Chat move"
		return
	}
	current := w.layout.leaves()
	if move.restore != nil {
		for i, n := range move.before.leaves() {
			*n = *current[move.restore[i]]
		}
	} else {
		// A single directional drop preserves the order of the other leaves.
		chat := current[move.to]
		current = slices.Delete(current, move.to, move.to+1)
		current = slices.Insert(current, move.from, chat)
		for i, n := range move.before.leaves() {
			*n = *current[i]
		}
	}
	w.layout, w.focus = move.before, move.from
	w.draft.set("")
	w.notice = "Restored Chat position"
	if move.temporary {
		w.name, w.layoutEdited = move.name, move.edited
		return
	}
	w.remember()
}
