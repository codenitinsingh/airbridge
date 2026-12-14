//go:build !windows

package tray

func Notify(title, body string) {}

func Run(stop chan struct{}, onStatus func()) {
	<-stop
}
