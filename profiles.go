// SPDX-License-Identifier: MIT
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const gameExecutable = "AssassinsCreed_Dx9.exe"
const gameDigest = "2fa8d50c60398cc249c6d908de46b15f48e445dd0c605b5956e94fa2f445a713"
const folder = "AC1ModernGraphics"
const manifestFile = folder + "/install.json"
const launchFile = folder + "/launch.sh"

//go:embed assets LICENSE
var assets embed.FS

type component struct {
	name   string
	data   []byte
	source *archive
}

func (c component) mode() fs.FileMode {
	if c.name == launchFile {
		return 0755
	}
	return 0644
}

func profileFiles(profile, platform, game string) ([]component, error) {
	var files []component
	var readErr error
	include := func(name, src string) {
		b, err := assets.ReadFile(src)
		if err != nil {
			readErr = err
			return
		}
		switch src {
		case "assets/vkBasalt.conf":
			shaders := filepath.Join(game, folder, "Shaders")
			if strings.ContainsAny(shaders, "\n\r\"") {
				readErr = fmt.Errorf("unsupported shader path %q", shaders)
				return
			}
			b = []byte(strings.ReplaceAll(string(b), "@SHADERS@", shaders))
		case "assets/EaglePatchAC1.ini":
			if platform != "linux" && profile != "rtx" {
				b = []byte(strings.Replace(string(b), "FramerateLimit=0", "FramerateLimit=60", 1))
			}
		}
		files = append(files, component{name, b, nil})
	}
	external := func(name string, a *archive) { files = append(files, component{name, nil, a}) }

	if profile != "shader" && profile != "reshade" && profile != "vulkan" && profile != "rtx" {
		return nil, fmt.Errorf("unknown profile %q", profile)
	}
	if profile == "vulkan" && platform != "linux" {
		return nil, fmt.Errorf("vulkan requires x86-64 Linux and Proton WoW64")
	}
	if profile == "rtx" && platform != "linux" && platform != "windows" {
		return nil, fmt.Errorf("rtx requires Windows or Linux and an RTX GPU")
	}

	include(folder+"/LICENSE.txt", "LICENSE")
	if profile != "rtx" {
		include(folder+"/Shaders/AC1ModernGraphics.fx", "assets/AC1ModernGraphics.fx")
	}
	if profile == "shader" || profile == "reshade" {
		include(folder+"/AC1ModernGraphics.ini", "assets/AC1ModernGraphics.ini")
	}
	if profile == "shader" {
		return files, readErr
	}
	external("dinput8.dll", &loader)
	external("scripts/EaglePatchAC1.asi", &eagle)
	include("scripts/EaglePatchAC1.ini", "assets/EaglePatchAC1.ini")
	if platform == "linux" {
		include(launchFile, "assets/launch.sh")
	}
	if profile != "rtx" {
		external("scripts/AltairFix.asi", &altair)
		include("scripts/AltairFix.toml", "assets/AltairFix.toml")
		if platform == "linux" {
			include("dxvk.conf", "assets/dxvk.conf")
		}
	}
	switch profile {
	case "reshade":
		external("d3d9.dll", &reshade)
		include("ReShade.ini", "assets/ReShade.ini")
	case "vulkan":
		external(folder+"/libvkbasalt.so", &vk)
		include(folder+"/vulkan/implicit_layer.d/ac1graphics.json", "assets/ac1graphics.json")
		include(folder+"/vkBasalt.conf", "assets/vkBasalt.conf")
	case "rtx":
		external("scripts/AC1RTX.asi", &acRTX)
		include("scripts/AC1RTX.ini", "assets/rtx/AC1RTX.ini")
		include(".trex/bridge.conf", "assets/rtx/bridge.conf")
		include("rtx.conf", "assets/rtx/rtx.conf")
		include("rtx-remix/colorgrade/AC1Daylight.conf", "assets/rtx/AC1Daylight.conf")
		include("dxvk.conf", "assets/rtx/dxvk.conf")
	}
	return files, readErr
}

func findGame(root *os.Root, profile string) error {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	exe := ""
	for _, e := range entries {
		if strings.EqualFold(e.Name(), gameExecutable) {
			if exe != "" {
				return fmt.Errorf("multiple DX9 executables in %s", root.Name())
			}
			exe = e.Name()
		}
	}
	if exe == "" {
		return fmt.Errorf("select the folder containing %s", gameExecutable)
	}
	hash, err := fileDigest(root, exe)
	if err != nil {
		return err
	}
	if hash != gameDigest && profile != "shader" {
		return fmt.Errorf("unrecognized DX9 build, use -profile shader with your own ReShade installation")
	}
	if profile == "rtx" {
		required := []struct{ name, hash string }{
			{".trex/nvngx_dlssd.dll", "4bc7ea5fcb2f32cf86bc2cb072e8d2860914a0be511cbdcb2fc206c1d9d83b80"},
			{"d3d9.dll", "eb046a0acb8b49d43da7448af8fc9c07fcdbd2f551fa8d2e0e2e1f5403dfa4eb"},
			{".trex/NvRemixBridge.exe", "c2023349f32cf534f01501c140af5fc20f4cd02b9b7f4d12189de1ec18fa9ffa"},
			{".trex/d3d9.dll", "6fff996c2b96ae0681465ca96ecae253bcf53753e97cfe6de6583e91556d9d7f"},
		}
		for _, check := range required {
			got, err := fileDigest(root, check.name)
			if err != nil || got != check.hash {
				return fmt.Errorf("this experimental profile needs the tested Remix Plus API 1.26 x86 runtime (%s). See docs/RTX.md", check.name)
			}
		}
	}
	return nil
}
