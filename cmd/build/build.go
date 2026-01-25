package build

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"strings"
	"io"
	"os"
	"path/filepath"
)

// ThemeMetadata es la estructura esperada en package.json
type ThemeMetadata struct {
	ThemeName string            `json:"theme_name"`
	Author    string            `json:"author"` // corregí el typo "autohr" → "author"
	URL       string            `json:"url"`
	Scripts   map[string]string `json:"scripts,omitempty"`
}

// BuildTheme empaqueta el directorio del tema en un archivo .zephrtheme
func BuildTheme(packageJsonPath string) error {
	// 1. Verificar que el archivo existe
	if _, err := os.Stat(packageJsonPath); os.IsNotExist(err) {
		return fmt.Errorf("el archivo no existe: %s", packageJsonPath)
	}

	// 2. Obtener el directorio padre del package.json
	themeDir := filepath.Dir(packageJsonPath)

	// 3. Leer package.json
	data, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return fmt.Errorf("no se pudo leer package.json: %w", err)
	}

	var meta ThemeMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return fmt.Errorf("package.json inválido: %w", err)
	}

	// Validaciones básicas
	if meta.ThemeName == "" {
		return fmt.Errorf("theme_name es obligatorio en package.json")
	}

	// Nombre del archivo de salida: basado en theme_name
	outputFile := filepath.Join(themeDir, meta.ThemeName+".zephrtheme")

	// 4. Crear el zip (.zephrtheme)
	zipFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("no se pudo crear el archivo %s: %w", outputFile, err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// 5. Añadir todos los archivos del directorio del tema
	err = filepath.Walk(themeDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Saltar el directorio raíz
		if path == themeDir {
			return nil
		}

		// Ruta relativa dentro del zip
		relPath, err := filepath.Rel(themeDir, path)
		if err != nil {
			return err
		}

		// No añadir directorios vacíos
		if info.IsDir() {
			return nil
		}

		// Ignorar archivos comunes que no deberían ir en el paquete
		if strings.HasPrefix(relPath, ".git") ||
			strings.Contains(relPath, "node_modules") ||
			strings.HasSuffix(relPath, ".DS_Store") {
			return nil
		}

		// Crear header
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Method = zip.Deflate

		w, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(w, f)
		if err != nil {
			return err
		}

		fmt.Printf("  añadido: %s\n", relPath)
		return nil
	})

	if err != nil {
		return fmt.Errorf("error al empaquetar archivos: %w", err)
	}

	fmt.Printf("\nTema '%s' construido correctamente → %s\n", meta.ThemeName, outputFile)
	return nil
}