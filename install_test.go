// SPDX-License-Identifier: MIT
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func gameDir(t *testing.T) *os.Root {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Assassin's Creed – prueba á")
	check(t, os.Mkdir(dir, 0755))
	r, err := os.OpenRoot(dir)
	check(t, err)
	t.Cleanup(func() { r.Close() })
	check(t, r.WriteFile(gameExecutable, []byte("synthetic"), 0644))
	return r
}
func mustRead(t *testing.T, r *os.Root, name string) string {
	t.Helper()
	b, err := r.ReadFile(name)
	check(t, err)
	return string(b)
}
func count(t *testing.T, r *os.Root, want int) {
	t.Helper()
	names, err := fs.ReadDir(r.FS(), ".")
	check(t, err)
	if len(names) != want {
		t.Fatalf("expected %d, got %v", want, names)
	}
}
func TestInstallAndRemove(t *testing.T) {
	r := gameDir(t)
	check(t, r.Mkdir("Saved Games", 0755))
	check(t, r.WriteFile("Saved Games/example.sav", []byte("save"), 0644))
	check(t, install(r, "shader", "linux", "", true))
	count(t, r, 2)
	for range 2 {
		check(t, install(r, "shader", "linux", "", false))
	}
	m, err := readRecord(r)
	check(t, err)
	if m == nil || len(m.Files) != 3 {
		t.Fatal(m)
	}
	check(t, verify(r, m))
	check(t, uninstall(r, m, true))
	check(t, verify(r, m))
	check(t, uninstall(r, m, false))
	count(t, r, 2)
	if mustRead(t, r, gameExecutable) != "synthetic" || mustRead(t, r, "Saved Games/example.sav") != "save" {
		t.Fatal("unrelated file changed")
	}
}
func TestModifiedAndShared(t *testing.T) {
	r := gameDir(t)
	check(t, r.Mkdir(folder, 0755))
	b, err := assets.ReadFile("LICENSE")
	check(t, err)
	check(t, r.WriteFile(folder+"/LICENSE.txt", b, 0644))
	check(t, install(r, "shader", "windows", "", false))
	m, err := readRecord(r)
	check(t, err)
	check(t, r.WriteFile(folder+"/AC1ModernGraphics.ini", []byte("custom"), 0644))
	if verify(r, m) == nil {
		t.Fatal("edit went undetected")
	}
	check(t, uninstall(r, m, false))
	if mustRead(t, r, folder+"/AC1ModernGraphics.ini") != "custom" || mustRead(t, r, folder+"/LICENSE.txt") != string(b) {
		t.Fatal("shared or modified file lost")
	}
}
func TestConflictsAndUnknownBuild(t *testing.T) {
	r := gameDir(t)
	for _, profile := range []string{"reshade", "rtx", "vulkan", "typo"} {
		if install(r, profile, "linux", t.TempDir(), false) == nil {
			t.Fatalf("unexpected install %s", profile)
		}
		count(t, r, 1)
	}
	check(t, r.Mkdir(folder, 0755))
	check(t, r.WriteFile(folder+"/AC1ModernGraphics.ini", []byte("existing"), 0644))
	if install(r, "shader", "darwin", "", false) == nil {
		t.Fatal("overwrote a preset")
	}
	if mustRead(t, r, folder+"/AC1ModernGraphics.ini") != "existing" {
		t.Fatal("changed user config")
	}
	if _, err := r.Stat(manifestFile); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("unexpected install record")
	}
}
func TestRejectTamperedManifest(t *testing.T) {
	r := gameDir(t)
	check(t, install(r, "shader", "linux", "", false))
	snapshot := mustRead(t, r, manifestFile)
	for _, edit := range []func(*record){
		func(m *record) { m.Files[0].Path = gameExecutable; m.Files[0].SHA256 = digest([]byte("synthetic")) },
		func(m *record) { m.Files[1].Path = "../outside" },
		func(m *record) { m.Files[0].SHA256 = "bad" },
		func(m *record) { m.Directories = append(m.Directories, "Saved Games") },
		func(m *record) { m.Files = m.Files[1:] },
	} {
		var v record
		check(t, json.Unmarshal([]byte(snapshot), &v))
		edit(&v)
		raw, err := json.Marshal(v)
		check(t, err)
		check(t, r.WriteFile(manifestFile, raw, 0644))
		if _, err := readRecord(r); err == nil {
			t.Fatal("invalid record accepted")
		}
	}
	if mustRead(t, r, gameExecutable) != "synthetic" {
		t.Fatal("executable changed")
	}
}
func TestLinksAndCase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires local symlink permission")
	}
	r := gameDir(t)
	target := t.TempDir()
	check(t, os.Symlink(target, filepath.Join(r.Name(), folder)))
	if install(r, "shader", "linux", "", false) == nil {
		t.Fatal("followed directory link")
	}
	check(t, r.Remove(folder))
	entries, err := os.ReadDir(target)
	check(t, err)
	if len(entries) != 0 {
		t.Fatal("external directory changed")
	}
	check(t, r.Mkdir(strings.ToLower(folder), 0755))
	if install(r, "shader", "linux", "", false) == nil {
		t.Fatal("ambiguous casing")
	}
}
func TestRollback(t *testing.T) {
	r := gameDir(t)
	files, err := profileFiles("shader", "linux", r.Name())
	check(t, err)
	m := record{Profile: "shader", Platform: "linux", Version: version}
	for _, c := range files {
		m.Files = append(m.Files, installedFile{c.name, digest(c.data), true})
	}
	check(t, r.Mkdir(folder, 0755))
	check(t, r.WriteFile(files[2].name, []byte("conflict"), 0644))
	if commitFiles(r, files, &m) == nil {
		t.Fatal("expected O_EXCL failure")
	}
	if mustRead(t, r, files[2].name) != "conflict" {
		t.Fatal("removed unrelated file")
	}
	left, err := fs.ReadDir(r.FS(), folder)
	check(t, err)
	if len(left) != 1 {
		t.Fatal("incomplete rollback", left)
	}
}
func TestArchives(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, member := range []string{"other/ignored", "known"} {
		f, err := zw.Create(member)
		check(t, err)
		_, err = f.Write([]byte(member))
		check(t, err)
	}
	check(t, zw.Close())
	data := append([]byte("SFX header"), buf.Bytes()...)
	a := archive{"example.zip", "", digest(data), "known"}
	b, err := a.extract(data)
	check(t, err)
	if string(b) != "known" {
		t.Fatal("wrong member")
	}
	if _, err := a.extract(buf.Bytes()); err == nil {
		t.Fatal("unexpected hash accepted")
	}
	a.member = "missing"
	if _, err := a.extract(data); err == nil {
		t.Fatal("missing member accepted")
	}
	if _, err := readLimited(strings.NewReader("too long"), 3); err == nil {
		t.Fatal("size limit ignored")
	}
}
func TestProfiles(t *testing.T) {
	for _, platform := range []string{"linux", "windows", "darwin"} {
		for _, profile := range []string{"shader", "vulkan", "reshade", "rtx"} {
			files, err := profileFiles(profile, platform, "/tmp/New Folder")
			if profile == "vulkan" && platform != "linux" || profile == "rtx" && platform == "darwin" {
				if err == nil {
					t.Fatal(platform, profile)
				}
				continue
			}
			check(t, err)
			seen := map[string]bool{}
			for _, c := range files {
				if seen[c.name] || !fs.ValidPath(c.name) || strings.Contains(c.name, ".exe") || strings.Contains(c.name, ".forge") {
					t.Fatal(c.name)
				}
				seen[c.name] = true
				if c.source == nil && (len(c.data) == 0 || bytes.Contains(c.data, []byte("@SHADERS@"))) {
					t.Fatal(c.name)
				}
				if c.source != nil && !strings.HasPrefix(c.source.url, "https://") {
					t.Fatal(c.name)
				}
			}
			if seen[launchFile] != (platform == "linux" && profile != "shader") {
				t.Fatal("launcher", platform, profile)
			}
			if seen["rtx-remix/colorgrade/AC1Daylight.conf"] != (profile == "rtx") {
				t.Fatal("unexpected color grade for profile", profile)
			}
			if seen["d3d9.dll"] != (profile == "reshade") || seen["scripts/AC1RTX.asi"] != (profile == "rtx") {
				t.Fatal("profile conflict")
			}
		}
	}
}

func TestRTXGrade(t *testing.T) {
	for _, platform := range []string{"windows", "linux"} {
		files, err := profileFiles("rtx", platform, "fixture")
		check(t, err)
		config := map[string]string{}
		for _, file := range files {
			if file.source == nil {
				config[file.name] = string(file.data)
			}
		}
		preset := ""
		for _, line := range strings.Split(config["rtx.conf"], "\n") {
			key, value, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(key) == "rtx.tonemap.gradePreset" {
				if preset != "" {
					t.Fatal("duplicate grade selection")
				}
				preset = strings.TrimSpace(value)
			}
		}
		grade := config["rtx-remix/colorgrade/"+preset+".conf"]
		if preset == "" || !strings.Contains(grade, "grade.contrast") {
			t.Fatal("missing RTX color grade for", platform)
		}
	}
}
