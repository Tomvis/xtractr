package xtractr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding/charmap"
	"golift.io/xtractr"
)

// TestCueWindows1251 covers Russian rips whose CUE is cp1251 while the audio
// file name on disk is UTF-8. Undecoded, the FILE line matched nothing and the
// titles became empty track names ("01 - .flac").
func TestCueWindows1251(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	flacName := "Кино - 1984 - Начальник Камчатки (Демо).flac"
	generateTestFLAC(t, filepath.Join(tmpDir, flacName), uint64(30*testSampleRate))

	cueContent := strings.Join([]string{
		`PERFORMER "Кино"`,
		`TITLE "Начальник Камчатки"`,
		`FILE "` + flacName + `" WAVE`,
		`  TRACK 01 AUDIO`,
		`    TITLE "Последний герой"`,
		`    INDEX 01 00:00:00`,
		`  TRACK 02 AUDIO`,
		`    TITLE "Каждую ночь"`,
		`    INDEX 01 00:15:00`,
	}, "\r\n") + "\r\n"

	encoded, err := charmap.Windows1251.NewEncoder().String(cueContent)
	require.NoError(t, err)

	cuePath := filepath.Join(tmpDir, "Кино - 1984 - Начальник Камчатки (Демо).cue")
	require.NoError(t, os.WriteFile(cuePath, []byte(encoded), 0o600))

	_, files, _, err := xtractr.ExtractCUE(&xtractr.XFile{
		FilePath:  cuePath,
		OutputDir: outputDir,
		FileMode:  0o600,
		DirMode:   0o755,
	})
	require.NoError(t, err)
	assert.Contains(t, files, filepath.Join(outputDir, "01 - Последний герой.flac"))
	assert.Contains(t, files, filepath.Join(outputDir, "02 - Каждую ночь.flac"))
}

// TestCueWindows1251RankedBelowLatin: chardet ranks ISO-8859-1 above
// windows-1251 for this real EAC sheet (Кино, MKK891CD3), so its top pick
// turned every title into Latin mojibake ("Ïåñíÿ áåç ñëîâ").
func TestCueWindows1251RankedBelowLatin(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	flacName := "Кино - Звезда по имени Солнце - Черновик (MKK891CD3).flac"
	generateTestFLAC(t, filepath.Join(tmpDir, flacName), uint64(30*testSampleRate))

	titles := []string{"Песня без слов (черновик)", "Невесёлая песня (черновик)", "Сказка (черновик)"}
	lines := []string{
		`REM GENRE Rock`,
		`REM DATE 1988 / 2019`,
		`REM DISCID 6A098D09`,
		`REM COMMENT "ExactAudioCopy v1.0b3"`,
		`PERFORMER "Кино"`,
		`TITLE "Звезда по имени Солнце - Черновик (Maschina Records, MKK891CD3)"`,
		`FILE "` + flacName + `" WAVE`,
		`  TRACK 01 AUDIO`,
		`    TITLE "` + titles[0] + `"`,
		`    PERFORMER "Кино"`,
		`    INDEX 01 00:00:00`,
		`  TRACK 02 AUDIO`,
		`    TITLE "` + titles[1] + `"`,
		`    PERFORMER "Кино"`,
		`    INDEX 01 00:03:00`,
		`  TRACK 03 AUDIO`,
		`    TITLE "` + titles[2] + `"`,
		`    PERFORMER "Кино"`,
		`    INDEX 01 00:06:00`,
	}

	encoded, err := charmap.Windows1251.NewEncoder().String(strings.Join(lines, "\r\n") + "\r\n")
	require.NoError(t, err)

	cuePath := filepath.Join(tmpDir, "Кино - Звезда по имени Солнце - Черновик (MKK891CD3).cue")
	require.NoError(t, os.WriteFile(cuePath, []byte(encoded), 0o600))

	_, files, _, err := xtractr.ExtractCUE(&xtractr.XFile{
		FilePath:  cuePath,
		OutputDir: outputDir,
		FileMode:  0o600,
		DirMode:   0o755,
	})
	require.NoError(t, err)

	for i, title := range titles {
		assert.Contains(t, files, filepath.Join(outputDir, "0"+string(rune('1'+i))+" - "+title+".flac"))
	}
}
