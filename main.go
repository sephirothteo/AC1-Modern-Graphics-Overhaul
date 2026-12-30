// SPDX-License-Identifier: MIT
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const title = "Assassin's Creed 1 - Modern Graphics Overhaul"

type options struct {
	game, profile, offline              string
	uninstall, verify, dry, showVersion bool
}

func defaultProfile() string {
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		return "vulkan"
	}
	return "reshade"
}

func ask(in *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)
	if !in.Scan() {
		return "", errors.New("cancelled / cancelado")
	}
	return strings.TrimSpace(in.Text()), nil
}

func suggestGame() string {
	home, _ := os.UserHomeDir()
	exe, _ := os.Executable()
	dirs := []string{filepath.Dir(exe), ".", filepath.Join(home, ".local/share/Steam/steamapps/common/Assassins Creed"),
		filepath.Join(home, ".steam/steam/steamapps/common/Assassins Creed"),
		filepath.Join(home, "Library/Application Support/Steam/steamapps/common/Assassins Creed")}
	if runtime.GOOS == "windows" {
		for _, k := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			dirs = append(dirs, filepath.Join(os.Getenv(k), "Steam", "steamapps", "common", "Assassins Creed"))
		}
	}
	for _, dir := range dirs {
		if info, err := os.Stat(filepath.Join(dir, gameExecutable)); err == nil && info.Mode().IsRegular() {
			abs, err := filepath.Abs(dir)
			if err == nil {
				return abs
			}
		}
	}
	return ""
}

func wizard(in *bufio.Scanner, o *options) error {
	fmt.Println(title, version)
	fmt.Println("Close the game first. / Cierra el juego antes de continuar.")
	candidate := suggestGame()
	if candidate != "" {
		fmt.Println("Detected / Detectado:", candidate)
	}
	v, err := ask(in, "Game folder / Carpeta del juego [Enter = detected / detectada] > ")
	if err != nil {
		return err
	}
	if v == "" {
		v = candidate
	}
	o.game = strings.Trim(v, "\"")
	fmt.Println("1  ReShade + DX9   | Windows or Wine, MSAA off / sin MSAA")
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		fmt.Println("2  Vulkan + MSAA   | Linux x86-64, Proton WoW64, Vulkan 1.3")
	}
	fmt.Println("3  Shader only     | Existing ReShade / ReShade ya instalado")
	if runtime.GOOS == "linux" || runtime.GOOS == "windows" {
		fmt.Println("4  RTX experiment  | Separate copy with Remix Plus 1.26 / Copia aparte con Remix Plus 1.26")
	}
	fmt.Println("5  Verify / Verificar")
	fmt.Println("6  Uninstall / Desinstalar")
	v, err = ask(in, "Choice / Opción > ")
	if err != nil {
		return err
	}
	switch v {
	case "1":
		o.profile = "reshade"
	case "2":
		o.profile = "vulkan"
	case "3":
		o.profile = "shader"
	case "4":
		o.profile = "rtx"
	case "5":
		o.verify = true
	case "6":
		o.uninstall = true
	default:
		return errors.New("cancelled / cancelado")
	}
	if o.verify {
		return nil
	}
	plan := *o
	plan.dry = true
	if err := run(plan); err != nil {
		return err
	}
	fmt.Println("Existing files stay in place. / Se conservarán los archivos existentes.")
	v, err = ask(in, "Continue? / ¿Continuar? [y/s/N] > ")
	if err != nil {
		return err
	}
	switch strings.ToLower(v) {
	case "y", "yes", "s", "si", "sí":
		return nil
	}
	return errors.New("cancelled / cancelado")
}

func run(o options) error {
	if o.game == "" {
		return fmt.Errorf("specify -game and the folder containing %s / indica la carpeta del juego", gameExecutable)
	}
	if o.verify && o.uninstall {
		return errors.New("choose only one action")
	}
	game, err := filepath.Abs(o.game)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(game)
	if err != nil {
		return err
	}
	defer root.Close()
	if o.verify || o.uninstall {
		m, err := readRecord(root)
		if err != nil {
			return err
		}
		if m == nil {
			return errors.New("no install record / no hay instalación registrada")
		}
		if o.uninstall {
			return uninstall(root, m, o.dry)
		}
		if err := verify(root, m); err != nil {
			return err
		}
		fmt.Println("Verified / Verificado", m.Profile, m.Version)
		return nil
	}
	if o.profile == "vulkan" && runtime.GOARCH != "amd64" {
		return errors.New("Vulkan requires an x86-64 host")
	}
	if err := install(root, o.profile, runtime.GOOS, o.offline, o.dry); err != nil {
		return err
	}
	if o.dry {
		return nil
	}
	fmt.Println("OK", title, version, o.profile)
	if o.profile == "shader" {
		fmt.Println("ReShade > Effect search path / Ruta de efectos:", filepath.Join(game, folder, "Shaders"))
		fmt.Println("Preset:", filepath.Join(game, folder, "AC1ModernGraphics.ini"))
		return nil
	}
	fmt.Println("Launch / Ejecuta", gameExecutable)
	if runtime.GOOS == "linux" {
		launcher := strings.ReplaceAll(filepath.Join(game, launchFile), "'", "'\\''")
		fmt.Printf("Steam launch options / Opciones de lanzamiento de Steam\nbash '%s' %%command%%\n", launcher)
	}
	switch o.profile {
	case "reshade":
		fmt.Println("MSAA off / sin MSAA. Wine and Proton need native d3dcompiler_47.")
	case "vulkan":
		fmt.Println("Enable 4x MSAA / Activa el MSAA 4x. Home / Inicio = toggle effects.")
	case "rtx":
		fmt.Println("Experimental. MSAA off / sin MSAA. Review docs/RTX.md.")
	}
	return nil
}

func start() error {
	var o options
	flag.StringVar(&o.game, "game", "", "DX9 game folder / Carpeta del juego")
	flag.StringVar(&o.profile, "profile", defaultProfile(), "reshade | vulkan | shader | rtx")
	flag.StringVar(&o.offline, "offline", "", "Read archives here, never connect / Leer archivos locales sin red")
	flag.BoolVar(&o.dry, "dry-run", false, "Preview without writes or downloads / Ver plan sin cambios ni descargas")
	flag.BoolVar(&o.uninstall, "uninstall", false, "Remove unchanged files added by the installer / Retirar solo archivos propios sin modificar")
	flag.BoolVar(&o.verify, "verify", false, "Compare with install record / Verificar la instalación")
	flag.BoolVar(&o.showVersion, "version", false, "Show version / Mostrar versión")
	flag.Parse()
	if o.showVersion {
		fmt.Println(title, version)
		return nil
	}
	if flag.NArg() != 0 {
		return errors.New("unexpected extra arguments, quote the game path")
	}
	if len(os.Args) == 1 {
		in := bufio.NewScanner(os.Stdin)
		err := wizard(in, &o)
		if err == nil {
			err = run(o)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		_, _ = ask(in, "Press Enter to exit / Pulsa Intro para salir ")
		if err != nil {
			os.Exit(1)
		}
		return nil
	}
	return run(o)
}

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
