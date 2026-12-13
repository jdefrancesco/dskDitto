//go:build unix

package manifest

import (
	"os"
	"syscall"

	"github.com/jdefrancesco/dskDitto/pkg/utils"
)

func fileIdentity(info os.FileInfo) (uint64, uint64) {
	if info == nil {
		return 0, 0
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0
	}
	// Device numbers are signed on some systems and unsigned on others.
	dev, ok := utils.ToUint64(stat.Dev)
	if !ok {
		return 0, stat.Ino
	}
	return dev, stat.Ino
}
