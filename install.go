// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

type installedFile struct {
	Path, SHA256 string
	Created      bool
}
type record struct {
	Profile, Platform, Version string
	Files                      []installedFile
	Directories                []string
}

// The install record cannot introduce arbitrary paths, even if hand edited.
// Detect case differences on case-sensitive volumes as Wine may otherwise
// load the wrong file. Never follow links to existing mods or saves.
func inspect(root *os.Root, name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, ":\\") {
		return nil, fs.ErrInvalid
	}
	parent := "."
	var info fs.FileInfo
	for _, part := range strings.Split(name, "/") {
		entries, err := fs.ReadDir(root.FS(), parent)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if part != e.Name() && strings.EqualFold(part, e.Name()) {
				return nil, fmt.Errorf("case conflict: %s vs %s", path.Join(parent, part), e.Name())
			}
		}
		parent = path.Join(parent, part)
		info, err = root.Lstat(parent)
		if err != nil {
			return nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing symlink %s", parent)
		}
		if parent != name && !info.IsDir() {
			return nil, fmt.Errorf("expected directory %s", parent)
		}
	}
	return info, nil
}
func fileDigest(root *os.Root, name string) (string, error) {
	info, err := inspect(root, name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected regular file %s", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func create(root *os.Root, name string, data []byte, mode fs.FileMode) error {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = root.Remove(name)
	}
	return err
}

func directories(files []component) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		dir := "."
		for _, part := range strings.Split(path.Dir(f.name), "/") {
			dir = path.Join(dir, part)
			if dir != "." && !seen[dir] {
				seen[dir] = true
				out = append(out, dir)
			}
		}
	}
	return out
}

func readRecord(root *os.Root) (*record, error) {
	info, err := inspect(root, manifestFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 64*1024 {
		return nil, fmt.Errorf("invalid %s", manifestFile)
	}
	f, err := root.Open(manifestFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	decoder := json.NewDecoder(io.LimitReader(f, 65537))
	decoder.DisallowUnknownFields()
	var m record
	if err := decoder.Decode(&m); err != nil {
		return nil, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("unexpected data in install record")
	}
	if m.Version != version {
		return nil, fmt.Errorf("use installer version %q to manage this copy", m.Version)
	}
	files, err := profileFiles(m.Profile, m.Platform, root.Name())
	if err != nil {
		return nil, err
	}
	if len(files) != len(m.Files) {
		return nil, errors.New("wrong number of files in record")
	}
	for i, c := range files {
		entry := m.Files[i]
		hash, err := hex.DecodeString(entry.SHA256)
		if entry.Path != c.name || err != nil || len(hash) != sha256.Size {
			return nil, fmt.Errorf("invalid entry %d in install record", i)
		}
	}
	dirs := directories(files)
	idx := 0
	for _, dir := range m.Directories {
		for idx < len(dirs) && dirs[idx] != dir {
			idx++
		}
		if idx == len(dirs) {
			return nil, fmt.Errorf("unexpected directory in install record %q", dir)
		}
		idx++
	}
	return &m, nil
}

func verify(root *os.Root, m *record) error {
	var faults []error
	for _, entry := range m.Files {
		got, err := fileDigest(root, entry.Path)
		if err != nil {
			faults = append(faults, err)
			continue
		}
		if got != entry.SHA256 {
			faults = append(faults, fmt.Errorf("changed: %s", entry.Path))
		}
	}
	return errors.Join(faults...)
}

func install(root *os.Root, profile, platform, offline string, dry bool) error {
	files, err := profileFiles(profile, platform, root.Name())
	if err != nil {
		return err
	}
	if err := findGame(root, profile); err != nil {
		return err
	}
	old, err := readRecord(root)
	if err != nil {
		return err
	}
	if old != nil {
		if old.Profile != profile || old.Platform != platform {
			return fmt.Errorf("%s is already installed. Uninstall it before changing profiles", old.Profile)
		}
		if err := verify(root, old); err != nil {
			return err
		}
		fmt.Println("Already installed and verified / Ya instalado y verificado.")
		return nil
	}
	// A conflicting user configuration is never replaced. Matching existing
	// files are shared and are left alone during uninstall.
	existing := map[string]string{}
	for _, c := range files {
		sum, err := fileDigest(root, c.name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		existing[c.name] = sum
		if sum != "" && c.source == nil && sum != digest(c.data) {
			return fmt.Errorf("existing file differs, kept %s", c.name)
		}
		if dry {
			label := "add"
			if sum != "" {
				label = "compare and keep"
			}
			fmt.Println(label, c.name)
			if c.source != nil {
				fmt.Println("  ", c.source.url, c.source.hash)
			}
		}
	}
	if dry {
		return nil
	}
	m := record{Profile: profile, Platform: platform, Version: version}
	for i, c := range files {
		if c.source != nil {
			files[i].data, err = c.source.fetch(offline)
			if err != nil {
				return fmt.Errorf("%s: %w", c.source.name, err)
			}
		}
		h := digest(files[i].data)
		old := existing[c.name]
		if old != "" && old != h {
			return fmt.Errorf("existing file differs, kept %s", c.name)
		}
		m.Files = append(m.Files, installedFile{c.name, h, old == ""})
	}
	return commitFiles(root, files, &m)
}

func commitFiles(root *os.Root, files []component, m *record) (err error) {
	var created []installedFile
	var raw []byte
	defer func() {
		if err == nil {
			return
		}
		if len(raw) > 0 {
			if current, e := root.ReadFile(manifestFile); e == nil && bytes.Equal(current, raw) {
				_ = root.Remove(manifestFile)
			}
		}
		for _, f := range created {
			if sum, e := fileDigest(root, f.Path); e == nil && sum == f.SHA256 {
				_ = root.Remove(f.Path)
			}
		}
		removeEmpty(root, m.Directories)
	}()
	for _, dir := range directories(files) {
		info, e := inspect(root, dir)
		if e == nil && info.IsDir() {
			continue
		}
		if !errors.Is(e, fs.ErrNotExist) {
			return fmt.Errorf("directory conflict at %s", dir)
		}
		if err = root.Mkdir(dir, 0755); err != nil {
			return err
		}
		m.Directories = append(m.Directories, dir)
	}
	// Record ownership before the payload, so an interrupted copy can be
	// cleaned up using the same uninstall command.
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err = create(root, manifestFile, b, 0644); err != nil {
		return err
	}
	raw = b
	for i, c := range files {
		if !m.Files[i].Created {
			continue
		}
		if err = create(root, c.name, c.data, c.mode()); err != nil {
			return err
		}
		created = append(created, m.Files[i])
	}
	return verify(root, m)
}

func removeEmpty(root *os.Root, dirs []string) {
	for i := len(dirs) - 1; i >= 0; i-- {
		if info, err := inspect(root, dirs[i]); err == nil && info.IsDir() {
			_ = root.Remove(dirs[i])
		}
	}
}

func uninstall(root *os.Root, m *record, dry bool) error {
	// Preflight the entire record so even a changed parent aborts before removal.
	var remove []installedFile
	for _, f := range m.Files {
		if !f.Created {
			fmt.Println("keep / conservar", f.Path)
			continue
		}
		h, err := fileDigest(root, f.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if h != f.SHA256 {
			fmt.Println("changed, kept / modificado, conservado", f.Path)
			continue
		}
		fmt.Println("remove / retirar", f.Path)
		remove = append(remove, f)
	}
	if dry {
		return nil
	}
	for _, f := range remove {
		now, err := fileDigest(root, f.Path)
		if err != nil {
			return err
		}
		if now != f.SHA256 {
			return fmt.Errorf("file changed while uninstalling, kept %s", f.Path)
		}
		if err := root.Remove(f.Path); err != nil {
			return err
		}
	}
	if err := root.Remove(manifestFile); err != nil {
		return err
	}
	removeEmpty(root, m.Directories)
	return nil
}
