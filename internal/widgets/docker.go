package widgets

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Docker 容器状态（通过 unix socket 读取）
type Docker struct{}

// Container 容器信息
type Container struct {
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
}

// DockerData 返回给前端的数据
type DockerData struct {
	Containers []Container `json:"containers"`
	Running    int         `json:"running"`
	Total      int         `json:"total"`
	UpdatedAt  int64       `json:"updatedAt"`
}

func (Docker) Type() string { return "docker" }

func (Docker) Preset() Preset {
	return Preset{
		Type:         "docker",
		Name:         "Docker 容器",
		Description:  "通过 Docker Socket 读取容器运行状态",
		DefaultTitle: "Docker 容器",
		DefaultSize:  "medium",
		DefaultTTL:   15,
		Fields: []Field{
			{Key: "socket", Label: "Socket 路径", Type: "text", Default: "/var/run/docker.sock"},
			{Key: "all", Label: "显示已停止容器", Type: "switch", Default: true},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 15},
		},
		DefaultOptions: map[string]any{"socket": "/var/run/docker.sock", "all": true, "refresh": 15},
	}
}

func (Docker) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	socket := optString(opt, "socket", "/var/run/docker.sock")
	all := optBool(opt, "all", true)

	client := &http.Client{
		Timeout: 6 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", socket)
			},
		},
	}
	defer client.CloseIdleConnections()

	query := "all=0&limit=200"
	if all {
		query = "all=1&limit=200"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/json?"+query, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 Docker Socket 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Docker API 返回 HTTP %d", resp.StatusCode)
	}

	var raw []struct {
		Names  []string `json:"Names"`
		Image  string   `json:"Image"`
		State  string   `json:"State"`
		Status string   `json:"Status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("解析容器列表失败: %w", err)
	}

	data := &DockerData{UpdatedAt: time.Now().Unix()}
	for _, c := range raw {
		name := ""
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		if name == "" {
			name = c.Image
		}
		if c.State == "running" {
			data.Running++
		}
		data.Containers = append(data.Containers, Container{
			Name:   name,
			Image:  c.Image,
			State:  c.State,
			Status: c.Status,
		})
	}
	sort.SliceStable(data.Containers, func(i, j int) bool {
		return data.Containers[i].Name < data.Containers[j].Name
	})
	data.Total = len(data.Containers)
	return data, nil
}
