package main

import (
	"fishlauncher/internal/app"
	"fishlauncher/internal/shell"
	"log"
	"os"

	"github.com/egoist/mygo"
)

// main 启动 FishLauncher：单实例运行，就绪后创建面板并进入事件循环。
func main() {
	// 普通权限辅助模式：由管理员启动器拉起，只执行一次 shell 动词后退出，
	// 不参与提权、单实例锁和界面初始化。
	if len(os.Args) > 1 && os.Args[1] == shell.ShellHelperFlag {
		os.Exit(shell.RunShellHelper(os.Args[2:]))
	}
	// 读取 NTFS MFT 和 USN Journal 需要管理员权限。普通权限启动时先通过
	// UAC 申请提权并重启自身；用户取消提权则继续以普通权限运行，文件搜索
	// 会显示需要管理员权限的提示。
	if !shell.IsElevated() && shell.RelaunchElevated() {
		return
	}
	// 已有实例时直接退出，第二次启动会通过 OnSecondInstance 通知原实例。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	launcher := app.NewLauncher()
	mygo.App.SetName("FishLauncher")
	// 附属应用：不在 Dock/任务栏占位置，面板关闭也不结束应用。
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnSecondInstance(func([]string, string) {})
	// Quitting 区分“真正退出”和“只是隐藏面板”，供窗口关闭与托盘菜单判断。
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) { launcher.Quitting = true })
	mygo.App.OnQuitCanceled(func() { launcher.Quitting = false })
	// OnWillQuit 在系统关机/注销时也会同步调用，适合把文件索引缓存落盘。
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if err := launcher.Files.Save(); err != nil {
			log.Print("save file database: ", err)
		}
	})
	mygo.App.WhenReady(func() {
		launcher.Ready()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
