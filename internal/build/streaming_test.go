package build_test

import (
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ravilock/brikipedia-mapper/internal/build"
	"github.com/stretchr/testify/require"
)

func TestBuildStreamsLargeSQLDump(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	for _, table := range []string{"page", "linktarget", "pagelinks", "categorylinks", "redirect"} {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+table+".sql.gz"))
		require.NoError(t, err)
		z := gzip.NewWriter(f)
		_, err = fmt.Fprintf(z, "CREATE TABLE `%s` (id int);\n", table)
		require.NoError(t, err)
		if table == "pagelinks" {
			_, err = fmt.Fprint(z, "INSERT INTO `pagelinks` VALUES\n")
			require.NoError(t, err)
			// More than 100 MiB of SQL in one INSERT, with targets that do not exist.
			block := strings.Repeat("(1,0,999,'"+strings.Repeat("a", 100)+"'),\n", 1000)
			for i := 0; i < 1000; i++ {
				_, err = z.Write([]byte(block))
				require.NoError(t, err)
			}
			_, err = fmt.Fprint(z, "(1,0,999);\n")
			require.NoError(t, err)
		}
		_, err = fmt.Fprint(z, "-- Dump completed on 2026-12-01\n")
		require.NoError(t, err)
		require.NoError(t, z.Close())
		require.NoError(t, f.Close())
	}
	copyXML(t, dir, "empty.xml.bz2")
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	done := make(chan uint64, 1)
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		var peak uint64
		for {
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			if stats.HeapAlloc > peak {
				peak = stats.HeapAlloc
			}
			select {
			case <-stop:
				done <- peak
				return
			case <-ticker.C:
			}
		}
	}()
	err := build.Run(dir, out)
	close(stop)
	peak := <-done
	require.NoError(t, err)
	require.Less(t, peak, baseline.HeapAlloc+64*1024*1024, "heap grew by %d bytes", peak-baseline.HeapAlloc)
}
