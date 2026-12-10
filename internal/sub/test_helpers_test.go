package sub

import (
	"path/filepath"
	"testing"

	"github.com/poise52/3x-ui/v3/internal/database/dbtest"
)

func initSubDB(t *testing.T) {
	t.Helper()
	dbtest.InitDB(t, filepath.Join(t.TempDir(), "x-ui.db"))
}
