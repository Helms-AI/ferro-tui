package mod

import _ "embed"

//go:embed mission_planning.json
var missionPlanningSource string

var bundledMission = bundledForm("Mission planning", missionPlanningSource)

// MissionPlanningTemplate returns a blank local brief with no execution permissions.
func MissionPlanningTemplate() (Manifest, error) { return bundledMission() }
