package mod

import "errors"

// FormTemplate copies the registered render-only design into a new draft
// without its saved defaults, menu placement or registration.
func (e Entry) FormTemplate(title string) (Manifest, error) {
	if !label(title) {
		return Manifest{}, errors.New("Use a form title of 1–80 bytes")
	}
	current, err := e.currentRenderForm()
	if err != nil {
		return Manifest{}, err
	}
	preview := formDesignPreview(current, current)
	preview, err = preview.WithTitle(title)
	if err != nil {
		return Manifest{}, err
	}
	var draft Draft
	if err := draft.Push(preview); err != nil {
		return Manifest{}, errors.New("Form cannot fit in a preview")
	}
	return preview, nil
}

func (e Entry) currentRenderForm() (Manifest, error) {
	if e.CLI || e.Disabled || e.Problem != "" || !renderOnlyForm(e.Manifest) {
		return Manifest{}, errors.New("Choose an enabled render-only form")
	}
	current, _, err := e.checkedRoute("offline", false)
	if err != nil || current.CLI || current.ID != e.ID || !renderOnlyForm(current.Manifest) {
		return Manifest{}, errors.New("Form changed · reopen")
	}
	return current.Manifest, nil
}
