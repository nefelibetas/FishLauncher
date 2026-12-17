package launcher

// HomeLayout 是主页根页面的显示形式。默认统一为列表。
type HomeLayout string

const (
	HomeLayoutList HomeLayout = "list"
	HomeLayoutGrid HomeLayout = "grid"
)

// NormalizeHomeLayout 把未知或空值归一到默认的列表布局。
func NormalizeHomeLayout(layout HomeLayout) HomeLayout {
	if layout == HomeLayoutGrid {
		return HomeLayoutGrid
	}
	return HomeLayoutList
}
