package mod

type MetricID string
type MetricDescriptor struct {
	ID        MetricID `json:"id"`
	Title     string   `json:"title"`
	Discovery string   `json:"discovery"`
}

const (
	MetricFiles         MetricID = "workspace.files"
	MetricTools         MetricID = "tools.ready"
	MetricCheck         MetricID = "run.check"
	MetricTest          MetricID = "run.test"
	MetricBuild         MetricID = "run.build"
	MetricBranch        MetricID = "git.branch"
	MetricAgents        MetricID = "agents.running"
	MetricOperation     MetricID = "git.operation"
	MetricModsReady     MetricID = "mods.ready"
	MetricModsPaused    MetricID = "mods.paused"
	MetricModsDisabled  MetricID = "mods.disabled"
	MetricAgentActivity MetricID = "agents.activity"
)

// Preserve the order used by schema 2 clients and the example picker.
var dashboardMetrics = [...]MetricDescriptor{
	{MetricFiles, "Ferro files", "Ferro files"},
	{MetricTools, "Tools", "Tools"},
	{MetricCheck, "Check", "Last check"},
	{MetricTest, "Tests", "Last test"},
	{MetricBuild, "Build", "Last build"},
	{MetricBranch, "Branch", "Git branch"},
	{MetricAgents, "Agent requests", "Running agents"},
	{MetricOperation, "Operation", "Git operation"},
	{MetricModsReady, "Ready Mods", "Ready Mods"},
	{MetricModsPaused, "Paused Mods", "Paused Mods"},
	{MetricModsDisabled, "Disabled Mods", "Disabled Mods"},
	{MetricAgentActivity, "Agent activity", "Agent activity"},
}

func LookupMetric(id MetricID) (MetricDescriptor, bool) {
	for _, metric := range dashboardMetrics {
		if metric.ID == id {
			return metric, true
		}
	}
	return MetricDescriptor{}, false
}
