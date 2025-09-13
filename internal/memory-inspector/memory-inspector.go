package memoryinspector

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

type MemoryInpector struct {
	interval time.Duration
	stopChan chan bool
	wg       sync.WaitGroup
}

type MemoryStats struct {
	Alloc      string
	TotalAlloc string
	Sys        string
	HeapAlloc  string
	HeapSys    string
	NumGC      uint32
	LastGC     string
}

func NewMemoryInspector(interval time.Duration) *MemoryInpector {
	return &MemoryInpector{
		interval: interval,
		stopChan: make(chan bool),
	}
}

func (mem *MemoryInpector) Start() {
	mem.wg.Add(1)
	go mem.execute()
	log.Info().Msg("Memory Inspector started")
}

func (mem *MemoryInpector) Stop() {
	close(mem.stopChan)
	mem.wg.Wait()
	log.Info().Msg("Memory Inspector stopped")
}

func (mem *MemoryInpector) execute() {
	ticker := time.NewTicker(mem.interval)

	defer mem.wg.Done()
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			mem.logMemoryUsage()
		case <-mem.stopChan:
			return
		}
	}

}

func (mem *MemoryInpector) logMemoryUsage() {
	stats := mem.getMemoryStats()

	log.Info().
		Msgf("\n=== MEMORY USAGE ===\nAlloc: %s\nHeapAlloc: %s\nSys: %s\nTotalAlloc: %s\nHeapSys: %s\nNumGC: %d\nLastGC: %s\n====================",
			stats.Alloc,
			stats.HeapAlloc,
			stats.Sys,
			stats.TotalAlloc,
			stats.HeapSys,
			stats.NumGC,
			stats.LastGC)
}

func (mem *MemoryInpector) getMemoryStats() MemoryStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return MemoryStats{
		Alloc:      formatBytes(m.Alloc),
		TotalAlloc: formatBytes(m.TotalAlloc),
		Sys:        formatBytes(m.Sys),
		HeapAlloc:  formatBytes(m.HeapAlloc),
		HeapSys:    formatBytes(m.HeapSys),
		NumGC:      m.NumGC,
		LastGC:     time.Unix(0, int64(m.LastGC)).Format("12:30:45"),
	}
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
