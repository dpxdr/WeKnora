//go:build cgo

package types

import (
	"os"
	"path/filepath"

	"github.com/yanyiwu/gojieba"
)

// Jieba is a global instance of Chinese text segmentation tool.
var Jieba = newJieba()

func newJieba() *gojieba.Jieba {
	dictDir := os.Getenv("JIEBA_DICT_DIR")
	if dictDir == "" {
		// Packaged builds ship the dictionaries next to the executable. Use
		// the relative directory name (and make it the working directory for
		// this lookup) so the C++ ifstream in gojieba never receives a
		// non-ASCII absolute path on Windows.
		if exe, err := os.Executable(); err == nil {
			exeDir := filepath.Dir(exe)
			if _, err := os.Stat(filepath.Join(exeDir, "jieba_dict", "jieba.dict.utf8")); err == nil {
				if err := os.Chdir(exeDir); err == nil {
					dictDir = "jieba_dict"
				}
			}
		}
	}
	if dictDir == "" {
		return gojieba.NewJieba()
	}

	return gojieba.NewJieba(
		filepath.Join(dictDir, "jieba.dict.utf8"),
		filepath.Join(dictDir, "hmm_model.utf8"),
		filepath.Join(dictDir, "user.dict.utf8"),
		filepath.Join(dictDir, "idf.utf8"),
		filepath.Join(dictDir, "stop_words.utf8"),
	)
}
