package pathutils

import (
	"os"
	"path/filepath"
)

func GetBinaryDir() (string, error) {
	// Obtiene la ruta completa del ejecutable (ej: /usr/local/bin/myapp)
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	
	// Evalúa enlaces simbólicos para obtener la ruta real
	resPath, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", err
	}

	// Devuelve solo el directorio (ej: /usr/local/bin)
	return filepath.Dir(resPath), nil
}