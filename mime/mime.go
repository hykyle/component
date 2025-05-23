package mime

import (
	"path/filepath"

	gomime "github.com/cubewise-code/go-mime"
)

// ContentType 根据扩展名获取http的content_type
func ContentType(fileName string) string {
	ext := filepath.Ext(fileName)
	return gomime.TypeByExtension(ext)
}
