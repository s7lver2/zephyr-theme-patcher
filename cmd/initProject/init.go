package initProject

import (
	"fmt"
	"embed"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/schollz/progressbar/v3"
)

// Init copia los archivos de la carpeta embebida "templates" al directorio actual
func Init(templates embed.FS) error {
	destDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("no se pudo obtener directorio actual: %w", err)
	}

	// Contador de archivos para la barra de progreso
	var fileCount int
	err = fs.WalkDir(templates, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			fileCount++
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("no se pudo contar archivos embebidos: %w", err)
	}

	if fileCount == 0 {
		fmt.Println("No se encontraron archivos en la carpeta embebida 'templates/'")
		return nil
	}

	// Barra de progreso solo para archivos
	bar := progressbar.NewOptions(fileCount,
		progressbar.OptionSetDescription("Copiando plantilla"),
		progressbar.OptionSetWidth(35),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
	)

	// Recorrido recursivo real
	err = fs.WalkDir(templates, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ruta relativa dentro de "templates"
		relPath, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}

		// Ruta completa de destino
		destPath := filepath.Join(destDir, relPath)

		if d.IsDir() {
			// Crear la carpeta de destino si no existe
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return fmt.Errorf("no se pudo crear carpeta %s: %w", destPath, err)
			}
			return nil
		}

		// Es un archivo → copiarlo
		// Skip si ya existe
		if _, err := os.Stat(destPath); err == nil {
			bar.Add(1)
			// Opcional: fmt.Printf("  ya existe → omitiendo: %s\n", relPath)
			return nil
		}

		// Abrir archivo embebido
		srcFile, err := templates.Open(path)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("no se pudo abrir %s: %w", path, err)
		}
		defer srcFile.Close()

		// Crear archivo destino
		destFile, err := os.Create(destPath)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("no se pudo crear %s: %w", destPath, err)
		}
		defer destFile.Close()

		// Copiar contenido
		if _, err = io.Copy(destFile, srcFile); err != nil {
			bar.Finish()
			return fmt.Errorf("error copiando %s: %w", path, err)
		}

		bar.Add(1)
		// Opcional: fmt.Printf("  copiado: %s\n", relPath)

		return nil
	})

	if err != nil {
		bar.Finish()
		return fmt.Errorf("error durante la copia recursiva: %w", err)
	}

	bar.Finish()
	fmt.Printf("\n¡Inicialización completada! (%d archivos procesados)\n", fileCount)
	return nil
}