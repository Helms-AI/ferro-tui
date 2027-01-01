package studio

import "strings"

// Search only visible fields and retain the reviewed identity of each match.
func filterReplacements(refs []libraryRef, query string) []libraryRef {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return refs
	}
	var matches []libraryRef
candidate:
	for _, ref := range refs {
		key := strings.ToLower(ref.name + " " + ref.id)
		for _, term := range terms {
			if !strings.Contains(key, term) {
				continue candidate
			}
		}
		matches = append(matches, ref)
	}
	return matches
}
