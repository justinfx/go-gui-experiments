package main

import (
	"os"
	"strconv"
)

// launchSelect selects the node GGUIX_SELECT_ID names once the graph is
// loaded (used for screenshots, no clicking needed).
func (a *app) launchSelect() {
	id, err := strconv.ParseInt(os.Getenv("GGUIX_SELECT_ID"), 10, 64)
	if err != nil || id == 0 {
		return
	}
	a.selectNode(id, nil)
}
