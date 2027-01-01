//go:build ghostty_oracle

package ghostty

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/plugins/terminal/internal/library"
)

//go:embed manifest.json
var manifestJSON []byte

var defaultLoad struct {
	once sync.Once
	err  error
}

// LoadDefault loads libghostty-vt using the embedded oracle manifest.
func LoadDefault() error {
	defaultLoad.once.Do(func() {
		path, err := library.Find(manifestJSON)
		if err != nil {
			defaultLoad.err = err
			return
		}
		defaultLoad.err = Load(path)
	})
	return defaultLoad.err
}
