package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// usageStats is what the settings show of what ClipDeck takes: the memory
// of its process, and the disk of its store and its pictures.
type usageStats struct {
	Memory     uint64 // bytes in memory now; 0 when the system does not say
	Peak       uint64 // the most it took since the app started
	StoreBytes int64  // the store file
	ImageBytes int64  // the pictures of the history and the snippets
	Images     int    // how many pictures there are
}

// imagesEvery is how long the count of the pictures' folder stands: reading
// it means a stat per picture, which a number measured twice a second does not
// need. A change to the store reads it again.
const imagesEvery = 15 * time.Second

// measure reads what ClipDeck takes now: the memory of the process, the size
// of the store, and, when it is time or the store changed, the folder of
// pictures.
func (a *app) measure(now time.Time) {
	u := a.stats
	if m, ok := memoryUsage(); ok {
		u.Memory = m
		if m > u.Peak {
			u.Peak = m
		}
	}
	if fi, err := os.Stat(a.path); err == nil {
		u.StoreBytes = fi.Size()
	}
	if a.imagesAt.IsZero() || a.version != a.imagesVersion || now.Sub(a.imagesAt) >= imagesEvery {
		u.ImageBytes, u.Images = imagesOnDisk(filepath.Join(filepath.Dir(a.path), "images"))
		a.imagesAt, a.imagesVersion = now, a.version
	}
	a.stats = u
}

// imagesOnDisk counts the pictures in dir and their size in bytes, the small
// copy of each among them.
func imagesOnDisk(dir string) (int64, int) {
	var bytes int64
	var n int
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0
	}
	for _, e := range entries {
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		bytes += fi.Size()
		if !strings.HasSuffix(e.Name(), smallSuffix) {
			n++
		}
	}
	return bytes, n
}

// sizeText writes a size in bytes as people read it: 812 B, 3.4 KB, 41.2 MB.
func sizeText(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	v, units := float64(n)/unit, []string{"KB", "MB", "GB", "TB"}
	i := 0
	for v >= unit && i < len(units)-1 {
		v /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}
