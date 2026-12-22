// Package xdg resolve os diretórios de um aplicativo segundo o XDG, no macOS e
// no Linux.
//
// O parâmetro app é o nome do diretório do aplicativo. Uma variável XDG vazia
// conta como não definida.
package xdg

import (
	"os"
	"path/filepath"
)

// ConfigDir é $XDG_CONFIG_HOME/app, senão ~/.config/app.
func ConfigDir(app string) string {
	return appDir("XDG_CONFIG_HOME", ".config", app)
}

// DataDir é $XDG_DATA_HOME/app, senão ~/.local/share/app.
func DataDir(app string) string {
	return appDir("XDG_DATA_HOME", filepath.Join(".local", "share"), app)
}

// appDir usa a variável; sem ela, o caminho padrão dentro de $HOME.
func appDir(variable, fallback, app string) string {
	base := os.Getenv(variable)
	if base == "" {
		base = filepath.Join(os.Getenv("HOME"), fallback)
	}
	return filepath.Join(base, app)
}
