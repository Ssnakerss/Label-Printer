// Package browser открывает URL в браузере пользователя по умолчанию.
package browser

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Open открывает указанный URL в браузере по умолчанию.
// Вызов не ожидает закрытия браузера.
func Open(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // Linux, BSD и прочие.
		cmd = exec.Command("xdg-open", url)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("запуск браузера: %w", err)
	}

	return nil
}
