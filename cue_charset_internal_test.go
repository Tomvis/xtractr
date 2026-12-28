package xtractr

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

func TestLooksLikeLatinMojibake(t *testing.T) {
	t.Parallel()

	assert.True(t, looksLikeLatinMojibake([]byte(`TITLE "Ïåñíÿ áåç ñëîâ (÷åðíîâèê)"`)))
	assert.False(t, looksLikeLatinMojibake([]byte(`TITLE "Песня без слов (черновик)"`)))
	assert.False(t, looksLikeLatinMojibake([]byte(`PERFORMER "Björk"`+"\n"+`TITLE "Café Müller à l'été"`)))
	assert.False(t, looksLikeLatinMojibake([]byte(`TITLE "Plain ASCII"`)))
}

// TestDecodeLegacyCue round-trips an EAC style sheet through each charset.
// The short sheets matter most: chardet ranks ISO-8859-1 above the right
// charset for them, or a CJK charset it has no evidence for.
//
//nolint:gosmopolitan
func TestDecodeLegacyCue(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		charset   encoding.Encoding
		performer string
		titles    []string
	}{
		"windows-1252":          {charmap.Windows1252, "Motörhead", []string{"Ace of Spades", "Fast and Loose"}},
		"windows-1252 accents":  {charmap.Windows1252, "Indochine", []string{"Été", "Canary Bay"}},
		"windows-1252 quote":    {charmap.Windows1252, "Dio", []string{"Don’t Talk to Strangers", "Invisible"}},
		"windows-1251":          {charmap.Windows1251, "Аквариум", []string{"Капитан Африка", "Змея", "Рок-н-ролл мёртв"}},
		"windows-1251 short":    {charmap.Windows1251, "Кино", []string{"Видели ночь"}},
		"windows-1251 one word": {charmap.Windows1251, "DDT", []string{"Дождь", "Intro"}},
		"koi8-r":                {charmap.KOI8R, "Аквариум", []string{"Капитан Африка", "Змея", "Рок-н-ролл мёртв"}},
		"windows-1253":          {charmap.Windows1253, "Μίκης Θεοδωράκης", []string{"Ο χορός του Ζορμπά"}},
		"shift-jis":             {japanese.ShiftJIS, "椎名林檎", []string{"正しい街", "歌舞伎町の女王", "丸の内サディスティック"}},
		"gbk":                   {simplifiedchinese.GBK, "崔健", []string{"新长征路上的摇滚", "不是我不明白", "一无所有"}},
		"big5":                  {traditionalchinese.Big5, "周杰倫", []string{"以父之名", "三年二班", "東風破", "你聽得到"}},
		"euc-kr":                {korean.EUCKR, "서태지와 아이들", []string{"우리들만의 추억", "죽음의 늪", "마지막 축제"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var sheet strings.Builder

			sheet.WriteString("REM GENRE Rock\r\nREM COMMENT \"ExactAudioCopy v1.0b3\"\r\n" +
				"PERFORMER \"" + test.performer + "\"\r\nFILE \"" + test.performer + ".flac\" WAVE\r\n")

			for _, title := range test.titles {
				sheet.WriteString("  TRACK 01 AUDIO\r\n    TITLE \"" + title + "\"\r\n    PERFORMER \"" +
					test.performer + "\"\r\n    INDEX 01 00:00:00\r\n")
			}

			encoded, err := test.charset.NewEncoder().Bytes([]byte(sheet.String()))
			require.NoError(t, err)
			assert.Equal(t, sheet.String(), string(decodeLegacyCue(encoded)))
		})
	}
}
