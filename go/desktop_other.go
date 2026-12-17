//go:build !windows

package main

import (
 "log"
 "net"
 "net/http"
)
func desktopError(e error){log.Print(e)}
func runDesktop(server *http.Server,ln net.Listener,url,dataDir,logPath string,autoOpen bool) error {
 return server.Serve(ln)
}
