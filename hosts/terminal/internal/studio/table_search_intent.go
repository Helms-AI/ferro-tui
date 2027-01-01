package studio

import (
	"errors"
	"regexp"
)

var (
	tableSearchStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:search|browse)\s+tables` + dashboardBrowserTarget)
	errTableSearch   = errors.New("Try “Search tables on Delivery”")
)

func parseTableSearch(text string) (board string, matched bool, err error) {
	return parseBoardBrowser(text, tableSearchStart, errTableSearch)
}
