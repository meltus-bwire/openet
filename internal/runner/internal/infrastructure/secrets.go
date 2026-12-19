package infrastructure

import (
	"os"
	"strings"
)

// TakeSecrets removes every OPENET_SECRET_ variable from the process environment.
// @returns the removed variables by name.
func TakeSecrets() map[string]string {
	values := map[string]string{}
	for _, pair := range os.Environ() {
		key, value, _ := strings.Cut(pair, "=")
		if strings.HasPrefix(strings.ToUpper(key), prefixOPENETSECRET) {
			values[key] = value
			os.Unsetenv(key)
		}
	}
	return values
}
