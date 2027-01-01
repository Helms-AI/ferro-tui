package studio

// Local submission and the follow-up editor use the same starter routes.
var dashboardStarters = [...]struct {
	title   string
	matches func(string) bool
}{
	{"Mod health", modHealthRequest.MatchString},
	{"Agent monitor", agentMonitorRequest.MatchString},
	{"Git dashboard", gitDashboardRequest.MatchString},
	{"Test monitor", isTestMonitorRequest},
	{"Project board", isProjectBoardRequest},
	{"Project explorer", isProjectExplorerRequest},
}

func requestedDashboardStarter(text string) string {
	for _, starter := range dashboardStarters {
		if starter.matches(text) {
			return starter.title
		}
	}
	return ""
}
