package launcher

import "github.com/egoist/mygo"

func AppId(installApp mygo.InstalledApp) string {
	return installApp.ID
}

func FileId() string {
	return ""
}

func WebId() string {
	return ""
}

func Clipboard() string {
	return ""
}

func BookmarksId() string {
	return ""
}
