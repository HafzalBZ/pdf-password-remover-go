package pdfpasswordremover

import (
	"embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed engine/qpdf
var arm64Engine []byte

//go:embed engine/qpdf-x86_64
var amd64Engine []byte

//go:embed engine/macos-*/bin/qpdf engine/macos-*/lib/libqpdf.30.dylib
var macEngine embed.FS

//go:embed engine/windows-x86_64/*
var windowsEngine embed.FS

func DecryptPDF(file, password string) ([]byte, error) {
	if strings.ContainsAny(password, "\r\n\x00") {
		return nil, errors.New("invalid password format")
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" && !(runtime.GOOS == "windows" && runtime.GOARCH == "amd64") {
		return nil, errors.New("unsupported platform for bundled qpdf")
	}
	var engine []byte
	switch runtime.GOARCH {
	case "arm64":
		engine = arm64Engine
	case "amd64":
		engine = amd64Engine
	default:
		return nil, errors.New("bundled qpdf requires ARM64 or x86-64")
	}
	dir, err := os.MkdirTemp("", "pdf-remover-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	executable := filepath.Join(dir, "qpdf")
	if runtime.GOOS == "windows" {
		const assets = "engine/windows-x86_64"
		entries, err := windowsEngine.ReadDir(assets)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			data, err := windowsEngine.ReadFile(assets + "/" + entry.Name())
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(dir, entry.Name()), data, 0700); err != nil {
				return nil, err
			}
		}
		return runEngine(filepath.Join(dir, "qpdf.exe"), path, password)
	}
	if runtime.GOOS == "darwin" {
		folder := "macos-arm64"
		if runtime.GOARCH == "amd64" {
			folder = "macos-x86_64"
		}
		engine, err = macEngine.ReadFile("engine/" + folder + "/bin/qpdf")
		if err != nil {
			return nil, err
		}
		library, err := macEngine.ReadFile("engine/" + folder + "/lib/libqpdf.30.dylib")
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"bin", "lib"} {
			if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
				return nil, err
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "lib", "libqpdf.30.dylib"), library, 0600); err != nil {
			return nil, err
		}
		executable = filepath.Join(dir, "bin", "qpdf")
	}
	if err := os.WriteFile(executable, engine, 0700); err != nil {
		return nil, err
	}
	return runEngine(executable, path, password)
}

func runEngine(executable, path, password string) ([]byte, error) {
	cmd := exec.Command(executable, "--warning-exit-0", "--password-file=-", "--decrypt", path, "-")
	cmd.Stdin = strings.NewReader(password + "\n")
	return cmd.Output()
}
