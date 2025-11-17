package main

import (
	"fmt"
	"net"
	"sort"
)

// GetLocalIPs 获取本机所有的IPv4地址
func GetLocalIPs() ([]string, error) {
	var ips []string

	// 获取所有网络接口
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %v", err)
	}

	// 遍历所有网络接口，获取IPv4地址
	for _, iface := range interfaces {
		// 跳过禁用的接口
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		// 获取接口的地址
		addrs, err := iface.Addrs()
		if err != nil {
			continue // 跳过获取地址失败的接口
		}

		// 遍历所有地址
		for _, addr := range addrs {
			// 检查是否为IP地址
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() {
				continue
			}

			// 只添加IPv4地址
			ipv4 := ipNet.IP.To4()
			if ipv4 != nil {
				ips = append(ips, ipv4.String())
			}
		}
	}

	// 添加回环地址，方便本地测试
	ips = append(ips, "127.0.0.1")

	// 排序IP地址，使结果更加稳定
	sort.Strings(ips)

	return ips, nil
}