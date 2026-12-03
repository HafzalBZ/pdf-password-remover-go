package pdfpasswordremover

import (
    "errors"
    "os/exec"
    "path/filepath"
    "strings"
)

func DecryptPDF(file, password string) ([]byte, error) {
    if strings.ContainsAny(password, "\r\n\x00") {
        return nil, errors.New("invalid password format")
    }
    path, err := filepath.Abs(file)
    if err != nil {
        return nil, err
    }
    cmd := exec.Command("qpdf", "--warning-exit-0", "--password-file=-", "--decrypt", path, "-")
    cmd.Stdin = strings.NewReader(password + "\n")
    return cmd.Output()
}
