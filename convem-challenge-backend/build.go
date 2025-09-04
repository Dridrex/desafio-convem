package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

var functions = []struct {
	Name       string
	SourcePath string
}{
	{"createPixQRCode", "./cmd/api/createPixQRCode"},
	{"cashinWebhook", "./cmd/api/cashinWebhook"},
	{"processCashinConfirmation", "./processors/cashinConfirmation"},
	{"createCashOut", "./cmd/api/createCashOut"},
	{"cashOutWebhook", "./cmd/api/cashOutWebhook"},
	{"processCashOutConfirmation", "./processors/cashOutConfirmation"},
	{"getTransactions", "./cmd/api/getTransactions"},
}

func main() {
	fmt.Println("Limpando builds antigos...")
	os.RemoveAll("./bin")
	os.MkdirAll("./bin", os.ModePerm)

	for _, function := range functions {
		fmt.Printf("Compilando e empacotando %s...\n", function.Name)

		bootstrapPath := filepath.Join("bootstrap")
		cmd := exec.Command("go", "build", "-o", bootstrapPath, "-ldflags=-s -w", "-tags", "lambda.norpc", function.SourcePath)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("  -> Erro ao compilar %s: %s\n", function.Name, string(output))
			os.Exit(1)
		}

		zipPath := filepath.Join("bin", function.Name+".zip")
		zipFile, err := os.Create(zipPath)
		if err != nil {
			fmt.Printf("  -> Erro ao criar .zip em %s: %v\n", zipPath, err)
			os.Exit(1)
		}
		defer zipFile.Close()

		zipWriter := zip.NewWriter(zipFile)
		defer zipWriter.Close()

		fileToZip, err := os.Open(bootstrapPath)
		if err != nil {
			fmt.Printf("  -> Erro ao abrir binário %s: %v\n", bootstrapPath, err)
			os.Exit(1)
		}
		defer fileToZip.Close()

		info, _ := fileToZip.Stat()
		header, _ := zip.FileInfoHeader(info)
		header.Name = "bootstrap"
		header.Method = zip.Deflate

		writer, _ := zipWriter.CreateHeader(header)
		io.Copy(writer, fileToZip)
	}

	os.Remove("bootstrap")
	fmt.Println("Builds concluídos com sucesso!")
}
