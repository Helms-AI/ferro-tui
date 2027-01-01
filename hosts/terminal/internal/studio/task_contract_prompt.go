package studio

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Only describe destinations the supplied dashboard contract advertises.
// The data here is the host vocabulary, independent of the current project.
func taskDesignInstructions(dashboard mod.DashboardContract, tasks mod.TaskContract) string {
	if dashboard.SchemaVersion != tasks.DashboardSchema || !slices.Contains(dashboard.Components, "navigate") || !slices.Contains(dashboard.Components, "table") {
		return ""
	}
	var views []string
	for _, view := range tasks.Views {
		if slices.Contains(dashboard.Destinations, string(view.Destination)) {
			views = append(views, string(view.Destination)+" = "+strings.Join(view.Statuses, ", "))
		}
	}
	if len(views) == 0 {
		return ""
	}
	columns, _ := json.Marshal(tasks.Columns)
	return fmt.Sprintf("Task links use one table on the same board with \"label\":%q,\"columns\":%s and 1–%d rows. Use distinct task titles up to 80 bytes and exact statuses. Do not invent tasks. Without supplied rows omit the table. Matching statuses by link: %s.\n", tasks.Table, columns, tasks.MaxRows, strings.Join(views, ". "))
}
