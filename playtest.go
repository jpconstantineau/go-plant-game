//go:build playtest

package main

import (
	"os"
	"strconv"
)

func init() {
	port, err := strconv.ParseUint(os.Getenv("PLAY_PORT"), 10, 16)
	if err != nil || port < 1024 {
		panic("invalid test port")
	}
	platform.WebviewUserDataPath = os.Getenv("PLAY_PROFILE")
	platform.AdditionalBrowserArgs = []string{"--remote-debugging-port=" + strconv.Itoa(int(port))}
}
