package apply // o donde prefieras ponerlo

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ScriptMetadata solo necesitamos la parte de scripts
type ScriptMetadata struct {
	Scripts map[string]string `json:"scripts"`
}

func ApplyTheme(themeArg string, customCommand string) error {
	// 1. Determinar la ruta completa del .zephrtheme
	var srcPath string

	// Si el argumento ya termina en .zephrtheme → es ruta directa
	if strings.HasSuffix(themeArg, ".zephrtheme") && filepath.IsAbs(themeArg) {
		srcPath = themeArg
	} else if strings.HasSuffix(themeArg, ".zephrtheme") {
		// Ruta relativa
		var err error
		srcPath, err = filepath.Abs(themeArg)
		if err != nil {
			return err
		}
	} else {
		// Solo nombre → buscar en directorio estándar de temas instalados
		themeDir := filepath.Join(os.Getenv("HOME"), ".local", "share", "zephyr-themes")
		srcPath = filepath.Join(themeDir, themeArg+".zephrtheme")
	}

	// Verificar existencia
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return fmt.Errorf("no se encuentra el tema: %s", srcPath)
	}

	// 2. Crear directorio temporal para extraer
	tempDir, err := os.MkdirTemp("", "zephyr-theme-*")
	if err != nil {
		return fmt.Errorf("no se pudo crear directorio temporal: %w", err)
	}
	defer os.RemoveAll(tempDir) // limpiar al finalizar

	fmt.Printf("Extrayendo tema a: %s\n", tempDir)

	// 3. Extraer el zip
	zipReader, err := zip.OpenReader(srcPath)
	if err != nil {
		return fmt.Errorf("no se pudo abrir .zephrtheme: %w", err)
	}
	defer zipReader.Close()

	for _, file := range zipReader.File {
		destPath := filepath.Join(tempDir, file.Name)

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, file.Mode()); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return err
		}
		defer outFile.Close()

		inFile, err := file.Open()
		if err != nil {
			return err
		}
		defer inFile.Close()

		if _, err = io.Copy(outFile, inFile); err != nil {
			return err
		}
	}

	// 4. Buscar package.json dentro del tema extraído
	packageJsonPath := filepath.Join(tempDir, "package.json")
	if _, err := os.Stat(packageJsonPath); os.IsNotExist(err) {
		return fmt.Errorf("no se encontró package.json dentro del tema")
	}

	// 5. Leer package.json
	data, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return fmt.Errorf("no se pudo leer package.json: %w", err)
	}

	var meta ScriptMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return fmt.Errorf("package.json inválido: %w", err)
	}

	// 6. Determinar qué comando ejecutar
	var cmdToRun string
	if customCommand != "" {
		cmdToRun = customCommand
		fmt.Printf("Usando comando personalizado: %s\n", cmdToRun)
	} else {
		installScript, exists := meta.Scripts["install"]
		if !exists || installScript == "" {
			return fmt.Errorf("no se encontró 'scripts.install' en package.json y no se pasó --command")
		}
		cmdToRun = installScript
		fmt.Printf("Ejecutando comando del package.json: %s\n", cmdToRun)
	}

	// 7. Ejecutar el comando en el directorio extraído
	execCmd := exec.Command("sh", "-c", cmdToRun)
	execCmd.Dir = tempDir
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Stdin = os.Stdin

	fmt.Println("----------------------------------------")
	fmt.Printf("Ejecutando en: %s\n", tempDir)
	fmt.Println("----------------------------------------")

	if err := execCmd.Run(); err != nil {
		return fmt.Errorf("falló la ejecución del comando de instalación: %w", err)
	}

	fmt.Println("----------------------------------------")
	fmt.Println("Tema aplicado correctamente.")
	return nil
}