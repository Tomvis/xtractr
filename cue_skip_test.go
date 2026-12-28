package xtractr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golift.io/xtractr"
)

// TestFindSkipsPerTrackCue: a CUE with one FILE per track describes a rip that
// is already split. It is not an archive; listing it made every extract fail.
func TestFindSkipsPerTrackCue(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	for _, name := range []string{"01 - Like A Virgin.flac", "02 - Stay.flac"} {
		generateTestFLAC(t, filepath.Join(tmpDir, name), uint64(testSampleRate))
	}

	cueContent := strings.Join([]string{
		`FILE "Madonna - Like A Virgin\01 - Like A Virgin.wav" WAVE`,
		`  TRACK 01 AUDIO`,
		`    INDEX 01 00:00:00`,
		`FILE "Madonna - Like A Virgin\02 - Stay.wav" WAVE`,
		`  TRACK 02 AUDIO`,
		`    INDEX 01 00:00:00`,
	}, "\n") + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "Like A Virgin.cue"), []byte(cueContent), 0o600))

	found := xtractr.FindCompressedFiles(xtractr.Filter{Path: tmpDir})
	assert.Empty(t, found.List())
}

// TestFindSkipsCueWithoutAudio: a CUE whose image is not in the folder has
// nothing to split (typically a per-track rip that kept the image's CUE).
func TestFindSkipsCueWithoutAudio(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	generateTestFLAC(t, filepath.Join(tmpDir, "01 - Ameno.flac"), uint64(testSampleRate))

	cueContent := strings.Join([]string{
		`FILE "Era - Era (Special Edition).wav" WAVE`,
		`  TRACK 01 AUDIO`,
		`    INDEX 01 00:00:00`,
		`  TRACK 02 AUDIO`,
		`    INDEX 01 04:00:00`,
	}, "\n") + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "Era - Era (Special Edition).cue"), []byte(cueContent), 0o600))

	found := xtractr.FindCompressedFiles(xtractr.Filter{Path: tmpDir})
	assert.Empty(t, found.List())
}

// TestFindSkipsCueWithUnsplittableImage: only FLAC and APE images can be
// split, so a WavPack image is left alone instead of failing every extract.
func TestFindSkipsCueWithUnsplittableImage(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "album.wv"), []byte("wvpk"), 0o600))

	cueContent := strings.Join([]string{
		`FILE "album.wv" WAVE`,
		`  TRACK 01 AUDIO`,
		`    INDEX 01 00:00:00`,
		`  TRACK 02 AUDIO`,
		`    INDEX 01 04:00:00`,
	}, "\n") + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "album.cue"), []byte(cueContent), 0o600))

	found := xtractr.FindCompressedFiles(xtractr.Filter{Path: tmpDir})
	assert.Empty(t, found.List())
}

// TestFindListsSplittableCue: a sheet with its image beside it is still listed,
// also when the FILE line says .wav, and so is a sheet that does not parse, so
// the extract can report what is wrong with it.
func TestFindListsSplittableCue(t *testing.T) {
	t.Parallel()

	const tracks = "  TRACK 01 AUDIO\n    INDEX 01 00:00:00\n  TRACK 02 AUDIO\n    INDEX 01 00:01:00\n"

	for name, content := range map[string]string{
		"album.cue":     "FILE \"album.flac\" WAVE\n" + tracks,
		"album.cue.txt": "FILE \"album.wav\" WAVE\n" + tracks,
		"broken.cue":    "not a cue sheet\n",
		"outside.cue":   "FILE \"../album.flac\" WAVE\n" + tracks,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			generateTestFLAC(t, filepath.Join(tmpDir, "album.flac"), uint64(2*testSampleRate))

			cuePath := filepath.Join(tmpDir, name)
			require.NoError(t, os.WriteFile(cuePath, []byte(content), 0o600))

			found := xtractr.FindCompressedFiles(xtractr.Filter{Path: tmpDir})
			assert.Equal(t, []string{cuePath}, found.List())
		})
	}
}
