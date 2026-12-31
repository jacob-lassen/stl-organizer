// The app: a local server that lives on the drive and opens in the browser.
package main

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/frontend"
	"github.com/jacob-lassen/stl-organizer/internal/web"
)

const address = "127.0.0.1:8750"

func main() {
	if err := run(); err != nil {
		fmt.Println("STL Organizer stopped:", err)
		fmt.Println("Press Enter to close this window.")
		fmt.Scanln()
		os.Exit(1)
	}
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	page, err := fs.Sub(frontend.Files, "dist")
	if err != nil {
		return err
	}
	app, err := web.New(filepath.Dir(exe), page)
	if err != nil {
		return err
	}

	// Listen before opening the browser, so the page is there when it asks.
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	url := "http://" + address
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		return err
	}

	fmt.Println("STL Organizer is running on", url)
	fmt.Println("Close this window to stop it.")
	return http.Serve(listener, app)
}
