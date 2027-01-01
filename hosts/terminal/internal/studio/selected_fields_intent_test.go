package studio

import "testing"

func TestSelectedFieldSyntax(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	for _, cmd := range []string{"Add field from workflow Daily", "Add fields Notes or Branch from workflow Daily", "Add fields Owner from workflow Daily from workflow Weekly", "Add field Owner and Branch from workflow Daily", "Add fields Owner from workflow Daily\nand post", "Add fields Owner from workflow"} {
		if matched, err := w.localDraftEdit(cmd); !matched || err == nil {
			t.Error("need correction", cmd)
		}
	}
}
