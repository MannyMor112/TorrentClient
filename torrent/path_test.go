package torrent

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpandPath(t *testing.T) {
	home := filepath.Join(t.TempDir(), "userhome")
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	} else {
		t.Setenv("HOME", home)
	}
	t.Setenv("STRATUM_TEST_ENV", "customdir")

	assert.Equal(t, "", ExpandPath(""))
	assert.Equal(t, filepath.Clean(home), ExpandPath("~"))
	assert.Equal(t, filepath.Clean(home), ExpandPath("$HOME"))
	assert.Equal(t, filepath.Join(home, "Downloads", "Stratum"), ExpandPath("~/Downloads/Stratum"))
	assert.Equal(t, filepath.Join(home, "Downloads", "Stratum"), ExpandPath("$HOME/Downloads/Stratum"))

	if runtime.GOOS == "windows" {
		assert.Equal(t, filepath.Join(home, "Downloads", "Stratum"), ExpandPath(`~\Downloads\Stratum`))
		assert.Equal(t, filepath.Join(home, "Downloads", "Stratum"), ExpandPath(`$HOME\Downloads\Stratum`))
	} else {
		assert.Equal(t, filepath.Clean(home+string(filepath.Separator)+`Downloads\Stratum`), ExpandPath(`~\Downloads\Stratum`))
		assert.Equal(t, filepath.Clean(home+string(filepath.Separator)+`Downloads\Stratum`), ExpandPath(`$HOME\Downloads\Stratum`))
	}

	assert.Equal(t, filepath.Join("relative", "customdir", "sub"), ExpandPath("relative/$STRATUM_TEST_ENV/sub"))

	abs := filepath.Join(home, "abs", "path")
	assert.Equal(t, abs, ExpandPath(abs))
}

func TestDefaultPaths(t *testing.T) {
	home := filepath.Join(t.TempDir(), "userhome")
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
		t.Setenv("AppData", filepath.Join(home, "AppData", "Roaming"))
	} else {
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	}

	cfgDir := DefaultConfigDir()
	dataDir := DefaultDataDir()
	dbPath := DefaultDatabasePath()
	cfgPath := DefaultConfigPath()

	assert.NotEmpty(t, cfgDir)
	assert.NotEmpty(t, dataDir)
	assert.NotEmpty(t, dbPath)
	assert.NotEmpty(t, cfgPath)

	assert.Equal(t, filepath.Clean(cfgDir), cfgDir)
	assert.Equal(t, filepath.Clean(dataDir), dataDir)
	assert.Equal(t, filepath.Join(home, "Downloads", "Stratum"), dataDir)
	assert.Equal(t, filepath.Join(cfgDir, "session.db"), dbPath)
	assert.Equal(t, filepath.Join(cfgDir, "config.yaml"), cfgPath)
}
