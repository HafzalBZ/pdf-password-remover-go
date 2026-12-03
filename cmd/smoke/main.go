package main

import (
    "log"
    "os"

    pdf "github.com/HafzalBZ/pdf-password-remover-go"
)

func main() {
    output, err := pdf.DecryptPDF(os.Args[1], os.Args[2])
    if err != nil {
        log.Fatal(err)
    }
    if _, err := os.Stdout.Write(output); err != nil {
        log.Fatal(err)
    }
}
