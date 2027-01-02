package mod

// DashboardHistory lists only dashboard designs.
func (e Entry) DashboardHistory() ([]DesignVersion, error) {
	if e.SchemaVersion != dashboardVersion {
		return nil, errDesignChanged
	}
	return e.DesignHistory()
}

// DashboardAt rejects workflow versions even when the entry is a form.
func (e Entry) DashboardAt(version DesignVersion) (Manifest, error) {
	if e.SchemaVersion != dashboardVersion {
		return Manifest{}, errDesignChanged
	}
	return e.DesignAt(version)
}
