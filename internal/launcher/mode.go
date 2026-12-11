// Package launcher holds the launcher's modes, state, and actions.
package launcher

// LauncherMode is the source a query searches, and the page ContentPane
// shows.
type LauncherMode string

const (
	ModeApps      LauncherMode = "app"
	ModeFiles     LauncherMode = "files"
	ModeWeb       LauncherMode = "web"
	ModeClipboard LauncherMode = "clipboard"
)

// DefaultMode is the mode the launcher starts in. It is a variable so a
// setting can change it later.
var DefaultMode = ModeApps

// AllModes lists every mode, for the Root action list and tests.
var AllModes = []LauncherMode{
	ModeApps,
	ModeFiles,
	ModeWeb,
	ModeClipboard,
}
