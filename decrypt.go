package pdfpasswordremover

import (
    _ "embed"
    "errors"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
)

//go:embed engine/qpdf
var engine []byte

func DecryptPDF(file, password string) ([]byte, error) {
    if strings.ContainsAny(password, "\r\n\x00") {
        return nil, errors.New("invalid password format")
    }
    path, err := filepath.Abs(file)
    if err != nil {
        return nil, err
    }
    if runtime.GOOS != "linux" || runtime.GOARCH != "arm64" {
        return nil, errors.New("bundled qpdf requires Linux ARM64")
    }
    dir, err := os.MkdirTemp("", "pdf-remover-")
    if err != nil {
        return nil, err
    }
    defer os.RemoveAll(dir)
    executable := filepath.Join(dir, "qpdf")
    if err := os.WriteFile(executable, engine, 0700); err != nil {
        return nil, err
    }
    cmd := exec.Command(executable, "--warning-exit-0", "--password-file=-", "--decrypt", path, "-")
    cmd.Stdin = strings.NewReader(password + "\n")
    return cmd.Output()
}
