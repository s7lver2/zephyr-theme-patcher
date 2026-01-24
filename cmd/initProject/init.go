package initProject

import (
	"fmt"
	"embed"
	"io"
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

	entries, err := templates.ReadDir("templates")
	if err != nil {
		return fmt.Errorf("no se pudo leer directorio embebido 'templates': %w", err)
	}

	// Filtramos solo archivos (no directorios)
	var files []os.DirEntry
	for _, e := range entries {
		if !e.IsDir() {
			files = append(files, e)
		}
	}

	fmt.Printf("Archivos embebidos encontrados (%d):\n", len(files))
	for _, f := range files {
    	fmt.Printf(" - %s\n", f.Name())
	}

	if len(files) == 0 {
		fmt.Println("No se encontraron archivos en la carpeta embebida 'templates/'")
		return nil
	}

	// Barra de progreso
	bar := progressbar.NewOptions(len(files),
		progressbar.OptionSetDescription("Copiando archivos de plantilla"),
		progressbar.OptionSetWidth(25),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
		// Opcional: colores bonitos (requiere term support)
		// progressbar.OptionSetTheme(progressbar.Theme{
		// 	Saucer:        "█",
		// 	SaucerHead:    "█",
		// 	SaucerTail:    "▒",
		// 	BarStart:      "[",
		// 	BarEnd:        "]",
		// }),
	)

	for _, entry := range files {
		name := entry.Name()
		srcPath := "templates/" + name
		destPath := filepath.Join(destDir, name)

		// Skip si ya existe
		if _, err := os.Stat(destPath); err == nil {
			fmt.Printf("  ya existe → omitiendo: %s\n", name)
			bar.Add(1) // Avanzamos igual para mantener la barra consistente
			continue
		}

		srcFile, err := templates.Open(srcPath)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("no se pudo abrir %s: %w", name, err)
		}
		defer srcFile.Close()

		destFile, err := os.Create(destPath)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("no se pudo crear %s: %w", name, err)
		}
		defer destFile.Close()

		_, err = io.Copy(destFile, srcFile)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("error copiando %s: %w", name, err)
		}

		bar.Add(1)
	}

	bar.Finish()
	fmt.Printf("¡Inicialización completada! (%d archivos procesados)\n", len(files))
	return nil
}