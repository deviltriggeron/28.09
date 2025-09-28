package entity

import (
	"net/url"
	"path"
	"strings"
)

func BuildTask(baseUrls string) []FileInfo {
	urls := strings.Split(baseUrls, ",")
	var res []FileInfo

	for _, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		res = append(res, newFileInfo(u))
	}

	return res
}

func newFileInfo(baseUrl string) FileInfo {
	return FileInfo{
		URLFile:    baseUrl,
		Filename:   getFilename(baseUrl),
		StatusFile: StatusPending,
	}
}

func getFilename(baseUrl string) string {
	u, err := url.Parse(baseUrl)
	if err != nil || u.Path == "" {
		return "unknown"
	}
	return path.Base(u.Path)
}
