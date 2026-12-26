//revive:disable-next-line:package-naming
package log

import (
	"fmt"
	"os"
)

type stderrWriter struct{}

func (stderrWriter) Write(str string) error {
	_, err := fmt.Fprintln(os.Stderr, str)
	return err
}
