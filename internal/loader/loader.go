package loader

import (
	"fmt"
	"io"
	e "main/internal/entity"
	"net/http"
	"os"
)

func DownloadFile(fileInfo *e.FileInfo) error {
	resp, err := http.Get(fileInfo.URLFile)
	if err != nil {
		return fmt.Errorf("error response to %s: %w", fileInfo.URLFile, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed status code: %d", resp.StatusCode)
	}

	os.Mkdir("downloads", 0755)

	f, err := os.Create("downloads" + "/" + fileInfo.Filename)
	if err != nil {
		return fmt.Errorf("error create file %s: %w", fileInfo.Filename, err)
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	if err != nil {
		return fmt.Errorf("error write data to file %s: %w", fileInfo.Filename, err)
	}
	return nil
}
