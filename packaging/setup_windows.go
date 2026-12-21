//go:build windows

// Per-user, offline installer. The game can also be run directly from the unzipped folder.
package main

import (
	"errors"
	"flag"
	"fmt"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
)

func webview() bool {
	for _, key := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		for _, path := range []string{`SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients`, `SOFTWARE\Microsoft\EdgeUpdate\Clients`} {
			k, err := registry.OpenKey(key, path, registry.READ)
			if err != nil {
				continue
			}
			names, _ := k.ReadSubKeyNames(-1)
			k.Close()
			for _, n := range names {
				child, err := registry.OpenKey(key, path+`\`+n, registry.QUERY_VALUE)
				if err != nil {
					continue
				}
				name, _, _ := child.GetStringValue("name")
				version, _, _ := child.GetStringValue("pv")
				child.Close()
				if name == "Microsoft Edge WebView2 Runtime" && version != "" && version != "0.0.0.0" {
					return true
				}
			}
		}
	}
	return false
}

const marker = "Plant Floor installation v1"

func install(source, dest string, remove, hasRuntime bool) error {
	if filepath.Clean(source) == filepath.Clean(dest) {
		return errors.New("run Setup from a separate extracted folder")
	}
	files := []string{"PlantFloor.exe", "Notices.txt", "Build.txt", "Readme.txt"}
	tag := filepath.Join(dest, ".plant-floor")
	b, _ := os.ReadFile(tag)
	existing, err := os.ReadDir(dest)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if (remove || len(existing) > 0) && string(b) != marker {
		return errors.New("choose an empty folder or a Plant Floor installation")
	}
	if remove {
		for _, name := range append(files, ".plant-floor") {
			if err := os.Remove(filepath.Join(dest, name)); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		fmt.Println("Removed Plant Floor. Saved games are unchanged.")
		return nil
	}
	if !hasRuntime {
		return errors.New("install Microsoft Edge WebView2 Evergreen Runtime for Windows x64 and run Setup again. Offline users can use the standalone runtime installer")
	}
	if err := os.MkdirAll(dest, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(tag, []byte(marker), 0600); err != nil {
		return err
	}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return err
		}
		tmp, err := os.CreateTemp(dest, "plant-*.tmp")
		if err != nil {
			return err
		}
		_, writeErr := tmp.Write(data)
		closeErr := tmp.Close()
		if writeErr != nil || closeErr != nil {
			os.Remove(tmp.Name())
			return errors.Join(writeErr, closeErr)
		}
		if err = os.Rename(tmp.Name(), filepath.Join(dest, name)); err != nil {
			os.Remove(tmp.Name())
			return err
		}
	}
	fmt.Println("Installed", filepath.Join(dest, files[0]))
	return nil
}
func main() {
	dest := flag.String("destination", filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "PlantFloor"), "Install path")
	remove := flag.Bool("remove", false, "Remove installed files and retain saves")
	flag.Parse()
	exe, err := os.Executable()
	if err == nil {
		err = install(filepath.Dir(exe), *dest, *remove, webview())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if len(os.Args) == 1 {
		fmt.Println("Press Enter to close")
		fmt.Scanln()
	}
	if err != nil {
		os.Exit(1)
	}
}
