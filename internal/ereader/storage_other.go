//go:build !unix

package ereader

func diskUsageUnix(path string) (free, total uint64) {
	return 0, 0
}
