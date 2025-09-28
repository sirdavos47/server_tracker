package main

import (
	"encoding/json"
	"net/http"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/net"
)

type Metrics struct {
	CPUPercent    float64            `json:"cpu_percent"`
	Memory        *mem.VirtualMemoryStat `json:"memory"`
	Disk          *disk.UsageStat    `json:"disk"`
	NetIO         []net.IOCountersStat   `json:"net_io"`
}

func getMetrics() (*Metrics, error) {
	cpuPercents, err := cpu.Percent(0, false)
	if err != nil || len(cpuPercents) == 0 {
		return nil, err
	}
	memStats, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	diskStats, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}
	netStats, err := net.IOCounters(false)
	if err != nil {
		return nil, err
	}
	return &Metrics{
		CPUPercent: cpuPercents[0],
		Memory:     memStats,
		Disk:       diskStats,
		NetIO:      netStats,
	}, nil
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	metrics, err := getMetrics()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error collecting metrics"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func main() {
	http.HandleFunc("/metrics", metricsHandler)
	http.ListenAndServe(":8080", nil)
}
