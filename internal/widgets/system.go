package widgets

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	gnet "github.com/shirou/gopsutil/v3/net"
)

const (
	sysHistLen      = 120
	sysSamplePeriod = 5 * time.Second
)

// SysSample 一条资源采样，供前端画曲线
type SysSample struct {
	T      int64   `json:"t"`
	CPU    float64 `json:"cpu"`
	Mem    float64 `json:"mem"`
	Disk   float64 `json:"disk"`
	Load   float64 `json:"load"`
	NetIn  float64 `json:"netIn"`  // bytes/s
	NetOut float64 `json:"netOut"` // bytes/s
}

var (
	sysHistMu    sync.Mutex
	sysHistories = map[string][]SysSample{}
	sysStarted   = map[string]bool{}
)

// System 本机资源监控
type System struct{}

// SystemData 返回给前端的数据
type SystemData struct {
	CPU         float64     `json:"cpu"`
	Cores       int         `json:"cores"`
	MemPercent  float64     `json:"memPercent"`
	MemUsed     uint64      `json:"memUsed"`
	MemTotal    uint64      `json:"memTotal"`
	DiskPercent float64     `json:"diskPercent"`
	DiskUsed    uint64      `json:"diskUsed"`
	DiskTotal   uint64      `json:"diskTotal"`
	DiskPath    string      `json:"diskPath"`
	Uptime      uint64      `json:"uptime"`
	Load1       float64     `json:"load1"`
	Load5       float64     `json:"load5"`
	Load15      float64     `json:"load15"`
	Hostname    string      `json:"hostname"`
	OS          string      `json:"os"`
	Platform    string      `json:"platform"`
	Arch        string      `json:"arch"`
	UpdatedAt   int64       `json:"updatedAt"`
	History     []SysSample `json:"history,omitempty"`
}

func (System) Type() string { return "system" }

func (System) Preset() Preset {
	return Preset{
		Type:         "system",
		Name:         "本机状态",
		Description:  "CPU / 内存 / 磁盘 / 负载 / 运行时长",
		DefaultTitle: "本机状态",
		DefaultSize:  "medium",
		DefaultTTL:   10,
		Fields: []Field{
			{Key: "path", Label: "磁盘挂载点", Type: "text", Default: "/"},
			{Key: "display", Label: "显示模式", Type: "select", Default: "graph", Options: []Option{
				{Value: "graph", Label: "曲线（任务管理器风格）"},
				{Value: "bars", Label: "进度条"},
				{Value: "rings", Label: "圆环仪表"},
			}},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 10},
		},
		DefaultOptions: map[string]any{"path": "/", "display": "graph", "refresh": 10},
	}
}

type sysSamplerState struct {
	netIn  uint64
	netOut uint64
	netAt  time.Time
}

// startSystemSampler 每个磁盘挂载点只启动一个后台采样器，5s 一条，保留 10 分钟。
func startSystemSampler(path string) {
	sysHistMu.Lock()
	if sysStarted[path] {
		sysHistMu.Unlock()
		return
	}
	sysStarted[path] = true
	sysHistMu.Unlock()

	go func() {
		st := &sysSamplerState{}
		record := func() {
			s := collectSysSample(path, st)
			sysHistMu.Lock()
			h := append(sysHistories[path], s)
			if len(h) > sysHistLen {
				h = h[len(h)-sysHistLen:]
			}
			sysHistories[path] = h
			sysHistMu.Unlock()
		}
		record()
		t := time.NewTicker(sysSamplePeriod)
		defer t.Stop()
		for range t.C {
			record()
		}
	}()
}

func collectSysSample(path string, st *sysSamplerState) SysSample {
	now := time.Now()
	s := SysSample{T: now.Unix()}
	if pct, err := cpu.Percent(0, false); err == nil && len(pct) > 0 {
		s.CPU = pct[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		s.Mem = vm.UsedPercent
	}
	if du, err := disk.Usage(path); err == nil {
		s.Disk = du.UsedPercent
	}
	if la, err := load.Avg(); err == nil {
		s.Load = la.Load1
	}
	if io, err := gnet.IOCounters(false); err == nil && len(io) > 0 {
		var in, out uint64
		for _, x := range io {
			in += x.BytesRecv
			out += x.BytesSent
		}
		if !st.netAt.IsZero() {
			if sec := now.Sub(st.netAt).Seconds(); sec > 0 {
				if in >= st.netIn {
					s.NetIn = float64(in-st.netIn) / sec
				}
				if out >= st.netOut {
					s.NetOut = float64(out-st.netOut) / sec
				}
			}
		}
		st.netIn, st.netOut, st.netAt = in, out, now
	}
	return s
}

func systemHistory(path string) []SysSample {
	sysHistMu.Lock()
	defer sysHistMu.Unlock()
	h := sysHistories[path]
	out := make([]SysSample, len(h))
	copy(out, h)
	return out
}

func (System) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	data := &SystemData{
		DiskPath:  optString(opt, "path", "/"),
		UpdatedAt: time.Now().Unix(),
		Arch:      runtime.GOARCH,
	}

	if pct, err := cpu.PercentWithContext(ctx, 250*time.Millisecond, false); err == nil && len(pct) > 0 {
		data.CPU = pct[0]
	}
	if cores, err := cpu.CountsWithContext(ctx, true); err == nil {
		data.Cores = cores
	}
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		data.MemPercent = vm.UsedPercent
		data.MemUsed = vm.Used
		data.MemTotal = vm.Total
	}
	if du, err := disk.UsageWithContext(ctx, data.DiskPath); err == nil {
		data.DiskPercent = du.UsedPercent
		data.DiskUsed = du.Used
		data.DiskTotal = du.Total
	}
	if la, err := load.AvgWithContext(ctx); err == nil {
		data.Load1, data.Load5, data.Load15 = la.Load1, la.Load5, la.Load15
	}
	if hi, err := host.InfoWithContext(ctx); err == nil {
		data.Hostname = hi.Hostname
		data.OS = hi.OS
		data.Platform = hi.Platform
		data.Uptime = hi.Uptime
	}
	if data.MemTotal == 0 && data.DiskTotal == 0 && data.Hostname == "" {
		return nil, fmt.Errorf("无法读取系统指标")
	}

	startSystemSampler(data.DiskPath)
	data.History = systemHistory(data.DiskPath)
	if len(data.History) == 0 {
		data.History = []SysSample{{
			T: data.UpdatedAt, CPU: data.CPU, Mem: data.MemPercent,
			Disk: data.DiskPercent, Load: data.Load1,
		}}
	}
	return data, nil
}
