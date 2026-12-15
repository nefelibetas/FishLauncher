package launcher

// ContextAction 是搜索结果右键菜单里的操作类型。界面层只负责发出动作，
// 具体执行由 app 根据条目来源处理。
type ContextAction string

const (
	// ContextRun 运行应用、打开文件，或复制选中的剪贴板条目。
	ContextRun ContextAction = "run"
	// ContextRunAsAdmin 以管理员身份运行应用。
	ContextRunAsAdmin ContextAction = "run-as-admin"
	// ContextCopyPath 复制条目的真实路径；快捷方式先解析到目标路径。
	ContextCopyPath ContextAction = "copy-path"
	// ContextOpenLocation 打开条目所在目录。
	ContextOpenLocation ContextAction = "open-location"
	// ContextPinHome 把应用固定到主页，等价于添加书签。
	ContextPinHome ContextAction = "pin-home"
	// ContextMoveUp 把主页固定书签上移一格。
	ContextMoveUp ContextAction = "move-up"
	// ContextMoveDown 把主页固定书签下移一格。
	ContextMoveDown ContextAction = "move-down"
	// ContextCopy 把剪贴板历史条目复制回系统剪贴板。
	ContextCopy ContextAction = "copy"
	// ContextDelete 从剪贴板历史删除条目。
	ContextDelete ContextAction = "delete"
	// ContextOpenWith 用 Windows 的“打开方式”对话框打开文件。
	ContextOpenWith ContextAction = "open-with"
	// ContextProperties 打开文件或应用的属性窗口。
	ContextProperties ContextAction = "properties"
)
