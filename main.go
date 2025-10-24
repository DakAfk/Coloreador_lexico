package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run . -- <ruta_archivo>")
		fmt.Println("Ejemplo: go run . -- test/valido1.go")
		return
	}

	path := ""
	for _, arg := range os.Args[1:] {
		if arg != "--" {
			path = arg
			break
		}
	}

	path = filepath.FromSlash(path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Println("❌ El archivo no existe:", path)
		return
	}

	if err := AnalyzeFile(path); err != nil {
		fmt.Println("Error durante el análisis:", err)
	}
}
