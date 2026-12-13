package app

import "golang.org/x/sys/windows"

func defaultDownloadDir() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
}
