package mod

// DashboardPackCheck reports template and distinct local target counts only after every view validates.
type DashboardPackCheck struct {
	Valid           bool   `json:"valid"`
	Templates       int    `json:"templates"`
	LocalReferences int    `json:"local_references,omitempty"`
	Issue           string `json:"issue,omitempty"`
}

// CheckDashboardPack uses the local preview loader without installing a Mod.
func CheckDashboardPack(path string) (DashboardPackCheck, error) {
	templates, err := LoadDashboardTemplates(path)
	if err != nil {
		return DashboardPackCheck{Issue: err.Error()}, err
	}
	return DashboardPackCheck{Valid: true, Templates: len(templates), LocalReferences: len(DashboardReferences(templates...))}, nil
}
