// SPDX-License-Identifier: MIT
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Only exact, versioned artifacts are accepted. Extract one named member in
// memory, even when the download is a self-extracting archive (ReShade).
type archive struct {
	name, url, hash, member string
}

const version = "1.3.0"

// AltairFix and vkBasalt keep their original binaries. AC1RTX changed in v1.2.0.
const releaseBase = "https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v"
const release = releaseBase + "1.0.0/"
const rtxRelease = releaseBase + "1.2.0/"

var loader = archive{"Ultimate-ASI-Loader-NoPDB.zip",
	"https://github.com/ThirteenAG/Ultimate-ASI-Loader/releases/download/v10.1.4/Ultimate-ASI-Loader-NoPDB.zip",
	"3b4b3a491ae0a55cb9c2a4ad0106dc4126368a7efb2e02d39d4f7119fd129a0a", "dinput8.dll"}
var eagle = archive{"EaglePatch+AC1.zip",
	"https://github.com/Rodrigo-Matsuura/EaglePatchPlus/releases/download/v1.5.2/EaglePatch%2BAC1.zip",
	"0cc33391ca5f190ed874b032e30aa2a0390ff3a46694a9daf3391b5b50cc9546", "scripts/EaglePatchAC1.asi"}
var reshade = archive{"ReShade_Setup_6.9.1.exe",
	"https://reshade.me/downloads/ReShade_Setup_6.9.1.exe",
	"383354d97bab8378bcc132e2e214010f7220f45021903108754bc4dac01b8eca", "ReShade32.dll"}
var altair = archive{"AltairFix-1.0.0-Release.zip", release + "AltairFix-1.0.0-Release.zip", "996d5f31157b76843988863c55628bb1486dd1681487de47f9ec9ca83f2827a4", "AltairFix.asi"}
var vk = archive{"vkBasalt-AC1ModernGraphics-x86_64.zip", release + "vkBasalt-AC1ModernGraphics-x86_64.zip", "b062e7d5b1e13071c6055fa279ad1d5607f006f262e4209998ede2e0f4d11849", "libvkbasalt.so"}
var acRTX = archive{"AC1RTX-AC1ModernGraphics-x86.zip", rtxRelease + "AC1RTX-AC1ModernGraphics-x86.zip", "a00d46cb409155a41c0a44c511970d3a031a5e1a6c49291c4267ce47153fff91", "AC1RTX.asi"}

func digest(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func readLimited(in io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("file exceeds size limit")
	}
	return b, nil
}

var httpClient = &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) > 8 || req.URL.Scheme != "https" {
		return errors.New("unexpected redirect")
	}
	return nil
}}

func (a archive) fetch(offline string) ([]byte, error) {
	var in io.ReadCloser
	if offline != "" {
		f, err := os.Open(filepath.Join(offline, a.name))
		if err != nil {
			return nil, err
		}
		in = f
	} else {
		fmt.Printf("GET %s\n", a.url)
		req, err := http.NewRequest(http.MethodGet, a.url, nil)
		if err != nil {
			return nil, err
		}
		if req.URL.Scheme != "https" {
			return nil, errors.New("HTTPS required")
		}
		req.Header.Set("User-Agent", "AC1ModernGraphics/"+version)
		res, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return nil, fmt.Errorf("%s returned %s", a.name, res.Status)
		}
		in = res.Body
	}
	defer in.Close()
	data, err := readLimited(in, 32<<20)
	if err != nil {
		return nil, err
	}
	return a.extract(data)
}

func (a archive) extract(data []byte) ([]byte, error) {
	if digest(data) != a.hash {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", a.name)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var member *zip.File
	for _, f := range z.File {
		if f.Name != a.member {
			continue
		}
		if member != nil || !f.Mode().IsRegular() {
			return nil, fmt.Errorf("unexpected entry for %s", a.member)
		}
		member = f
	}
	if member == nil || member.UncompressedSize64 == 0 || member.UncompressedSize64 > 32<<20 {
		return nil, fmt.Errorf("expected member %s missing or invalid in %s", a.member, a.name)
	}
	stream, err := member.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	return readLimited(stream, 32<<20)
}
