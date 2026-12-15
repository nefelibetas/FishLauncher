package design

import "github.com/egoist/mygo/style"

var (
	// Page 是窗口根布局：填满窗口，左右留出页面边距。背景只铺
	// PanelOpacity 的不透明度，让亚克力材质透出来；文本不受影响。
	Page = style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(0, SpaceSM),
		style.Background(PanelTint),
	)

	// SearchBar 是搜索框所在的行。
	SearchBar = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceSM),
		style.Padding(SpaceMD, SpaceMD),
		style.MinHeight(SearchMinHeight),
	)
	// SearchPrefix 是搜索框左侧的模式图标区；返回箭头与模式图标之间
	// 留出与搜索栏一致的间距。
	SearchPrefix = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceSM),
	)
	// SearchIcon 是搜索框左侧的图标，颜色随主题的次要文本；显隐与让位
	// 都走 MotionVisibility。
	SearchIcon = style.Of(
		style.FontSize(FontDisplay),
		style.TextColor(TextMuted),
		MotionVisibility,
	)
	// SearchInput 是搜索输入框：透明背景与边框，占满剩余宽度。
	SearchInput = style.Of(
		style.Grow(1),
		style.FontSize(FontTitle),
		style.Background(style.Transparent),
		style.BorderColor(style.Transparent),
		style.Focused(style.BorderColor(style.Transparent)),
		style.Hover(style.BorderColor(style.Transparent)),
		MotionFade,
	)

	// SearchEngineTrigger 是网页模式下搜索栏右侧的搜索引擎选择器。
	SearchEngineTrigger = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(6),
		style.Padding(SpaceXS, SpaceSM),
		style.Radius(RadiusSmall),
		style.NoShrink(true),
		style.Hover(style.Background(SurfaceHover)),
		style.Focused(style.Background(SurfaceHover)),
		MotionVisibility,
	)
	// SearchEngineIcon 是选择器上的引擎图标。
	SearchEngineIcon = style.Of(
		style.Width(14),
		style.Height(14),
		style.NoShrink(true),
	)
	// SearchEngineText 是选择器上的引擎名称。
	SearchEngineText = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
	)
	// SearchEngineChevron 是选择器上的展开箭头。
	SearchEngineChevron = style.Of(
		style.Width(14),
		style.Height(14),
		style.TextColor(TextMuted),
	)
	// SearchEngineMenu 是搜索引擎选项的弹出面板。
	SearchEngineMenu = style.Of(
		style.Background(MenuSurface),
		style.BorderWidth(1),
		style.BorderColor(Border),
		style.Radius(RadiusMedium),
		style.Padding(SpaceXS),
		style.MinWidth(160),
		MotionMenu,
		MenuEnter,
		MenuExit,
	)
	// SearchEngineDivider 是搜索引擎菜单中新增入口前的分隔线。
	SearchEngineDivider = style.Of(
		style.Width(style.Fill),
		style.Height(1),
		style.Background(Border),
		style.Margin(SpaceXS, 0),
	)
	// SearchEngineOption 是弹出的一个搜索引擎选项。
	SearchEngineOption = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceSM),
		style.Padding(6, SpaceSM),
		style.Radius(RadiusSmall),
		style.FontSize(FontBody),
		style.Hover(style.Background(MenuHover)),
		style.Focused(style.Background(MenuHover)),
		style.Checked(style.Background(MenuSelected)),
		MotionColors,
	)
	// SearchEngineOptionIcon 是弹出的搜索引擎选项的图标。
	SearchEngineOptionIcon = style.Of(
		style.Width(16),
		style.Height(16),
		style.NoShrink(true),
	)

	// UtilityBar 是内容区下方的工具栏：左侧动态快捷键提示，右侧固定设置入口。
	UtilityBar = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Height(UtilityHeight),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.Padding(0, SpaceMD),
		style.NoShrink(true),
	)
	// UtilityHints 是左侧动态快捷键提示组。
	UtilityHints = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceLG),
	)
	// UtilityHint 是单个快捷键提示：按键帽 + 动作文本。
	UtilityHint = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceXS),
	)
	// UtilityKey 是按键帽，比列表文本更小。
	UtilityKey = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.Background(RowHover),
		style.BorderWidth(1),
		style.BorderColor(Border),
		style.Radius(4),
		style.Padding(1, 6),
		style.NoWrap(true),
	)
	// UtilityLabel 是按键对应的动作文本。
	UtilityLabel = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.NoWrap(true),
	)
	// UtilitySettings 是右侧设置入口，图标与文本并排。
	UtilitySettings = style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.Gap(SpaceXS),
		style.Padding(SpaceXS, SpaceSM),
		style.Radius(RadiusSmall),
		style.Hover(style.Background(RowHover)),
		style.Cursor(style.CursorPointer),
		MotionColors,
	)
	// UtilitySettingsIcon 是设置入口的图标。
	UtilitySettingsIcon = style.Of(
		style.Width(UtilityIcon),
		style.Height(UtilityIcon),
		style.TextColor(TextMuted),
	)
	// UtilitySettingsText 是设置入口的文本。
	UtilitySettingsText = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.NoWrap(true),
	)

	// Form 是添加表单的外层：直接平铺在内容区，不套卡片。
	Form = style.Of(
		style.Width(style.Fill),
		style.Grow(1),
		style.Padding(SpaceLG, SpaceXL),
	)
	// FormBody 是表单内容的列，只负责间距和对齐。
	FormBody = style.Of(
		style.Direction(style.Vertical),
		style.Width(style.Fill),
		style.Grow(1),
		style.Gap(SpaceMD),
	)
	// FormTitle 是表单标题。
	FormTitle = style.Of(
		style.FontSize(FontTitle),
		style.TextColor(Text),
	)
	// FormHint 是表单字段的辅助说明。
	FormHint = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
	)
	// FormInput 是表单输入框。
	FormInput = style.Of(
		style.Width(style.Fill),
		style.MinHeight(36),
		style.Padding(SpaceSM, SpaceMD),
		style.FontSize(FontBody),
		style.Background(FieldSurface),
		style.BorderWidth(1),
		style.BorderColor(Border),
		style.Radius(RadiusSmall),
		MotionColors,
	)
	// FormError 是表单错误提示。
	FormError = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(Danger),
	)
	// FormActions 是表单按钮行，贴住内容区右下角。
	FormActions = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Justify(style.End),
		style.Gap(SpaceSM),
		style.PaddingTop(SpaceSM),
	)
	// FormSpacer 把按钮推到内容区底部。
	FormSpacer = style.Of(
		style.Grow(1),
		style.MinHeight(SpaceMD),
	)

	// ContextMenu 是右键菜单面板：独立的实色表面，带边框、圆角和短动效。
	ContextMenu = style.Of(
		style.Background(MenuSurface),
		style.BorderWidth(1),
		style.BorderColor(Border),
		style.Radius(RadiusMedium),
		style.Padding(SpaceXS),
		style.MinWidth(184),
		MotionMenu,
		MenuEnter,
	)
	// ContextMenuItem 是右键菜单的一行；图标与间距由菜单组件负责，
	// 这里只统一行高、圆角与悬停/聚焦反馈。
	ContextMenuItem = style.Of(
		style.Padding(6, SpaceSM),
		style.Radius(RadiusSmall),
		style.FontSize(FontBody),
	)
	// ContextMenuSeparator 是菜单分组之间的分隔线。
	ContextMenuSeparator = style.Of(
		style.Margin(SpaceXS, 0),
	)

	// Content 是内容区：占满搜索栏下方剩余的高度，列表自己滚动。
	Content = style.Of(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Padding(SpaceXS, 0),
	)
	// Row 是列表行：图标、正文、右侧信息三段式。
	Row = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(SpaceMD),
		style.Padding(SpaceSM, SpaceMD),
		style.MinHeight(RowMinHeight),
		style.TextColor(Text),
		style.Radius(RadiusMedium),
		style.Hover(style.Background(RowHover)),
		style.Focused(style.Background(RowHover)),
		MotionColors,
	)
	// EmptyState 是空列表或加载中的提示：图标在上、文本在下，居中。
	EmptyState = style.Of(
		style.Grow(1),
		style.Width(style.Fill),
		style.Direction(style.Vertical),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(SpaceMD),
		style.Padding(SpaceMD),
	)
	// EmptyStateIcon 是空态图标的尺寸与颜色。
	EmptyStateIcon = style.Of(
		style.Width(40),
		style.Height(40),
		style.TextColor(TextMuted),
		MotionColors,
	)
	// EmptyStateText 是空态提示文本。
	EmptyStateText = style.Of(
		style.FontSize(FontBody),
		style.TextColor(TextMuted),
		style.TextAlign(style.Center),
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
	// RowHighlight 是名称中命中搜索词的部分：加粗并跟随强调色。
	RowHighlight = style.Of(
		style.FontWeight(style.Bold),
		style.TextColor(Accent),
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

	// ClipboardSplit 是剪贴板模式内容区：左侧历史列表，右侧预览。
	ClipboardSplit = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Gap(SpaceMD),
	)
	// ClipboardListColumn 是左侧历史列表的列，宽度随面板伸缩但有上下限。
	ClipboardListColumn = style.Of(
		style.Width(style.Percent(42)),
		style.MinWidth(200),
		style.MaxWidth(380),
		style.Height(style.Fill),
		style.MinHeight(0),
	)
	// ClipboardDivider 是列表与预览之间的竖向分隔线。
	ClipboardDivider = style.Of(
		style.Width(1),
		style.Height(style.Fill),
		style.Background(Border),
		style.NoShrink(true),
	)
	// ClipboardPreview 是右侧预览列。
	ClipboardPreview = style.Of(
		style.Direction(style.Vertical),
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Grow(1),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Gap(SpaceSM),
	)
	// ClipboardPreviewScroll 让右侧内容（预览、元数据、格式）整体滚动。
	ClipboardPreviewScroll = style.Of(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Padding(SpaceMD),
	)
	// ClipboardPreviewContent 是预览滚动区内的纵向内容列。
	ClipboardPreviewContent = style.Of(
		style.Direction(style.Vertical),
		style.Width(style.Fill),
		style.Gap(SpaceMD),
	)
	// ClipboardPreviewHeader 是类型图标、类型名称与复制时间的标题行。
	ClipboardPreviewHeader = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(SpaceSM),
		style.Padding(SpaceSM, SpaceMD, 0, SpaceMD),
	)
	// ClipboardPreviewKindIcon 是预览标题里的类型图标。
	ClipboardPreviewKindIcon = style.Of(
		style.Width(20),
		style.Height(20),
		style.NoShrink(true),
	)
	// ClipboardPreviewTitle 是预览标题里的类型名称。
	ClipboardPreviewTitle = style.Of(
		style.FontSize(FontTitle),
		style.TextColor(Text),
	)
	// ClipboardPreviewBox 是文本等内容的预览框。
	ClipboardPreviewBox = style.Of(
		style.Direction(style.Vertical),
		style.Width(style.Fill),
		style.Padding(SpaceMD),
		style.Radius(RadiusMedium),
		style.Background(FieldSurface),
		style.BorderWidth(1),
		style.BorderColor(Border),
		style.Gap(SpaceSM),
	)
	// ClipboardPreviewImageBox 是图片预览框：固定高度并居中，保持比例。
	ClipboardPreviewImageBox = style.Of(
		style.Direction(style.Vertical),
		style.Width(style.Fill),
		style.Height(ClipboardPreviewHeight),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(SpaceSM),
		style.Radius(RadiusMedium),
		style.Background(FieldSurface),
		style.BorderWidth(1),
		style.BorderColor(Border),
	)
	// ClipboardPreviewImage 是图片预览元素，在框内按比例完整显示。
	ClipboardPreviewImage = style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
	)
	// ClipboardPreviewText 是文本预览正文，长单词/URL 也能断行。
	ClipboardPreviewText = style.Of(
		style.FontSize(FontBody),
		style.TextColor(Text),
		style.BreakAll(true),
	)
	// ClipboardPreviewPlaceholder 是图片加载中或无法预览时的占位文本。
	ClipboardPreviewPlaceholder = style.Of(
		style.FontSize(FontBody),
		style.TextColor(TextMuted),
	)
	// ClipboardSectionLabel 是“元数据”“格式”等分区标题。
	ClipboardSectionLabel = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
	)
	// ClipboardMetaRow 是一行元数据：左侧标签，右侧值。
	ClipboardMetaRow = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Align(style.Start),
		style.Gap(SpaceMD),
	)
	// ClipboardMetaLabel 是元数据的标签列。
	ClipboardMetaLabel = style.Of(
		style.FontSize(FontCaption),
		style.TextColor(TextMuted),
		style.Width(80),
		style.NoShrink(true),
	)
	// ClipboardMetaValue 是元数据的值，可换行。
	ClipboardMetaValue = style.Of(
		style.FontSize(FontBody),
		style.TextColor(Text),
		style.Grow(1),
		style.MinWidth(0),
		style.BreakAll(true),
	)
	// ClipboardFileRow 是文件预览中的一行。
	ClipboardFileRow = style.Of(
		style.Direction(style.Horizontal),
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(SpaceSM),
		style.Padding(SpaceXS, 0),
	)
)
