package gobotapi

import (
	"errors"
	rawTypes "github.com/GoBotApiOfficial/gobotapi/types/raw"
	"os"
	"path/filepath"
)

func (ctx *Client) DownloadFile(fileId, filePath string, progress rawTypes.ProgressCallable) error {
	bytes, err := ctx.DownloadBytes(fileId, progress)
	if err != nil {
		return err
	}
	res, err := os.Stat(filepath.Dir(filePath))
	if os.IsNotExist(err) {
		return errors.New("path not found")
	} else if err != nil {
		return err
	}
	return os.WriteFile(filePath, bytes, res.Mode().Perm()&^0o111)
}
