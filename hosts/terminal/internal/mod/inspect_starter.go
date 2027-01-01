package mod

import "errors"

// InspectStarter resolves only exact IDs listed in the bundled starter guide.
// The returned preview is independent of the catalog and any saved Mods.
func InspectStarter(id string) (Manifest, error) {
	guide, err := StarterGuide()
	if err != nil {
		return Manifest{}, err
	}
	for _, example := range guide.Starters {
		if example.ID == id {
			return BundledDraft(StarterRequest{SchemaVersion: example.SchemaVersion, Template: example.ID})
		}
	}
	return Manifest{}, errors.New("Choose an exact bundled starter ID")
}
