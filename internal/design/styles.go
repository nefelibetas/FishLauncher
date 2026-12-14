package design

import "github.com/egoist/mygo/style"

var (
	// Page 是窗口根布局：填满窗口，左右留出页面边距。
	Page = style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(0, SpaceSM),
	)

	// SearchBar 是搜索框所在的行。
	SearchBar = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceSM),
		style.Padding(SpaceMD, SpaceMD),
		style.MinHeight(SearchMinHeight),
	)
	// SearchPrefix 是搜索框左侧的模式图标区。
	SearchPrefix = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
	)
	// SearchIcon 是搜索框左侧的图标，颜色随主题的次要文本。
	SearchIcon = style.Of(
		style.FontSize(FontDisplay),
		style.TextColor(TextMuted),
	)
	// SearchInput 是搜索输入框：透明背景与边框，占满剩余宽度。
	SearchInput = style.Of(
		style.Grow(1),
		style.FontSize(FontTitle),
		style.Background(style.Transparent),
		style.BorderColor(style.Transparent),
		style.Focused(style.BorderColor(style.Transparent)),
		style.Hover(style.BorderColor(style.Transparent)),
	)

	// Content 是内容滚动区。
	Content = style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(SpaceXS, 0),
	)
	// Row 是列表行：图标、正文、右侧信息三段式。
	Row = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(SpaceMD),
		style.Padding(SpaceSM, SpaceMD),
		style.Margin(1, 0),
		style.MinHeight(RowMinHeight),
		style.Radius(RadiusMedium),
		style.Hover(style.Background(SurfaceHover)),
	)
	// RowSelected 是键盘选中的行，盖在普通行之上。
	RowSelected = style.Of(
		style.Background(SurfacePressed),
	)
	// RowIcon 是列表行左侧的图标。
	RowIcon = style.Of(
		style.Width(IconRow),
		style.Height(IconRow),
		style.NoShrink(true),
	)
	// RowBody 是列表行中间的名称与路径。
	RowBody = style.Of(
		style.Direction(style.Vertical),
		style.Grow(1),
		style.MinWidth(0),
		style.Gap(SpaceXS),
	)
	// RowTitle 是列表行的名称。
	RowTitle = style.Of(
		style.FontSize(FontTitle),
		style.TextColor(Text),
		style.SingleLine(true),
	)
	// RowDetail 是列表行的路径等次要文本。
	RowDetail = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.SingleLine(true),
	)
	// RowMeta 是列表行右侧的时间与大小。
	RowMeta = style.Of(
		style.Direction(style.Vertical),
		style.Align(style.End),
		style.Gap(SpaceXS),
		style.NoShrink(true),
	)
	// RowMetaText 是右侧时间与大小的文本。
	RowMetaText = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.TextAlign(style.End),
		style.NoWrap(true),
	)
)
