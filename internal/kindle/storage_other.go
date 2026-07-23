//go:build !unix

package kindle

func diskUsage(path string) (free, total uint64) {
	return 0, 0
}
