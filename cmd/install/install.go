package install

import (
	"fmt"
	"path/filepath"
	"os"
	"io"
)

func InstallTheme(srcPath string) error {
	// Verificar que existe y es .zephrtheme
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return fmt.Errorf("no se encuentra el archivo %s", srcPath)
	}
	if filepath.Ext(srcPath) != ".zephrtheme" {
		return fmt.Errorf("el archivo debe tener extensión .zephrtheme")
	}

	// Directorio de instalación (ajusta según tus necesidades)
	installBaseDir := filepath.Join(os.Getenv("HOME"), ".local", "share", "zephyr-themes")
	if err := os.MkdirAll(installBaseDir, 0755); err != nil {
		return fmt.Errorf("no se pudo crear directorio de instalación: %w", err)
	}

	// Nombre del archivo destino = mismo nombre que el original
	destFilename := filepath.Base(srcPath)
	destPath := filepath.Join(installBaseDir, destFilename)

	// Copiar el archivo
	if err := copyFile(srcPath, destPath); err != nil {
		return fmt.Errorf("no se pudo copiar el archivo: %w", err)
	}

	fmt.Printf("Tema instalado correctamente en:\n  %s\n", destPath)
	fmt.Println("Para activarlo, dependiendo de tu sistema zephyrOS, puedes necesitar:")
	fmt.Println("  zephyr-theme-tool apply", destFilename)
	// ^^^ este es solo un ejemplo; cámbialo según el comando real

	return nil
}

// copyFile helper
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}