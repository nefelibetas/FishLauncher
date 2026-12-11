package main

import (
	"fishlauncher/internal/app"
	"log"

	"github.com/egoist/mygo"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	launcher := app.NewLauncher()
	mygo.App.SetName("FishLauncher")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnSecondInstance(func([]string, string) {})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) { launcher.Quitting = true })
	mygo.App.OnQuitCanceled(func() { launcher.Quitting = false })
	mygo.App.WhenReady(func() {
		launcher.Ready()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
