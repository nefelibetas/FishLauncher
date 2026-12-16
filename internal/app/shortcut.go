package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// reservedShortcut 报告快捷键是否被启动器内部操作占用：Enter 用于提交，
// Ctrl+Enter 用于以管理员身份运行，因此任何以 Enter 为键的组合都不适合
// 作为全局唤出快捷键。
func reservedShortcut(shortcut ui.KeyShortcut) bool {
	return shortcut.Key == ui.KeyEnter
}

// initialShortcut 读取保存的全局快捷键并解析成 KeyShortcut。未保存过时使用
// 默认快捷键；保存值为空字符串表示用户清除了快捷键；保存值损坏或被内部
// 操作占用时回退默认。
func initialShortcut(stored *string) string {
	accelerator := defaultShortcut
	if stored != nil {
		accelerator = *stored
	}
	parsed, err := ui.ParseKeyShortcut(accelerator)
	if err != nil || reservedShortcut(parsed) {
		parsed, _ = ui.ParseKeyShortcut(defaultShortcut)
	}
	return parsed.Accelerator()
}

// pauseShortcut 在设置页开始录制快捷键时临时注销全局快捷键，避免系统先
// 拦下用户按下的组合键。
func (l *FishLauncher) pauseShortcut() {
	if l.activeShortcut == "" {
		return
	}
	mygo.GlobalShortcut.Unregister(l.activeShortcut)
	l.activeShortcut = ""
}

// applyShortcut 把设置页录制的新快捷键写入配置、托盘菜单并重新注册全局
// 快捷键。清除快捷键时加速键为空，只注销不再注册。
func (l *FishLauncher) applyShortcut(shortcut ui.KeyShortcut) {
	accelerator := shortcut.Accelerator()
	if l.settings.Shortcut == nil || *l.settings.Shortcut != accelerator {
		value := accelerator
		l.settings.Shortcut = &value
		saveSettings(l.settings)
	}
	if l.Shortcut != accelerator {
		l.Shortcut = accelerator
		if l.Tray != nil {
			l.refreshTrayMenu()
		}
	}
	l.bindGlobalShortcut(accelerator)
}

// bindGlobalShortcut 让当前注册的全局快捷键与 accelerator 一致。空字符串
// 表示不注册全球快捷键；重复调用同一值时短路，避免重复注册。
func (l *FishLauncher) bindGlobalShortcut(accelerator string) {
	if l.activeShortcut == accelerator &&
		(accelerator == "" || mygo.GlobalShortcut.IsRegistered(accelerator)) {
		return
	}
	if l.activeShortcut != "" {
		mygo.GlobalShortcut.Unregister(l.activeShortcut)
		l.activeShortcut = ""
	}
	if accelerator == "" {
		return
	}
	if err := mygo.GlobalShortcut.Register(accelerator, l.Toggle); err != nil {
		log.Print("register global shortcut: ", err)
		return
	}
	l.activeShortcut = accelerator
}
