//go:build !windows

package tray

func Run(stop chan struct{}, onStatus func()) {
	<-stop
}
