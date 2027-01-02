package mod

// ContributionContract describes manifest placement without listing registrations.
type ContributionContract struct {
	Version     int             `json:"version"`
	Menus       []string        `json:"menus"`
	CustomMenus bool            `json:"custom_menus"`
	Placement   []string        `json:"placement"`
	OpenKey     OpenKeyContract `json:"open_key"`
}

// OpenKeyContract describes pane launch shortcuts scoped to one menu.
type OpenKeyContract struct {
	Digits          []OpenKey `json:"digits"`
	Menu            string    `json:"menu"`
	Modifier        string    `json:"modifier"`
	FormSchema      int       `json:"form_schema"`
	DashboardSchema int       `json:"dashboard_schema"`
	RenderOnlyForms bool      `json:"render_only_forms"`
}

// Contributions returns a fresh versioned snapshot for the wizard and CLI.
func Contributions() ContributionContract {
	keys := OpenKeyContract{Menu: "Mods", Modifier: "Alt", FormSchema: formVersion, DashboardSchema: dashboardVersion, RenderOnlyForms: true}
	for digit := '0'; digit <= '9'; digit++ {
		key := OpenKey(string(digit))
		if key.Valid() {
			keys.Digits = append(keys.Digits, key)
		}
	}
	return ContributionContract{Version: 1, Menus: []string{keys.Menu, "Tools", "Settings", "Commands", "Agents", "Layout", "Choose pane"}, CustomMenus: true, Placement: []string{"before", "after"}, OpenKey: keys}
}
