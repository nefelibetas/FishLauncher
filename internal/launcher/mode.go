package launcher

type SearchMode string

const (
	ModeApps      SearchMode = "app"
	ModeFiles     SearchMode = "files"
	ModeWeb       SearchMode = "web"
	ModeClipboard SearchMode = "clipboard"
)

// DefaultMode 是启动器打开时的搜索模式，也是输入框的默认图标所对应的模式。
const DefaultMode = ModeApps

var AllModes = []SearchMode{
	ModeApps,
	ModeFiles,
	ModeWeb,
	ModeClipboard,
}
