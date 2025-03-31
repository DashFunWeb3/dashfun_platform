package tools

import (
	"net"
	"sort"
)

// GetRealIP 获取当前主机对外可用的 IPv4 地址
// 优先使用常见网卡名（eth0, en0, ens33 等），否则选第一个非 loopback 的 IPv4 地址
func GetRealIP(preferIFaces ...string) string {
	// 如果指定了优先网卡名称
	if len(preferIFaces) > 0 {
		for _, name := range preferIFaces {
			ip := getIPByInterfaceName(name)
			if ip != "" {
				return ip
			}
		}
	}

	// 默认尝试常用网卡名
	commonNames := []string{"eth0", "ens33", "en0"}
	for _, name := range commonNames {
		ip := getIPByInterfaceName(name)
		if ip != "" {
			return ip
		}
	}

	// 遍历所有网卡
	netIfs, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}

	// 稳定排序
	sort.Slice(netIfs, func(i, j int) bool {
		return netIfs[i].Name < netIfs[j].Name
	})

	for _, netIf := range netIfs {
		if netIf.Flags&net.FlagUp == 0 || netIf.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := netIf.Addrs()
		for _, addr := range addrs {
			if ip := extractIPv4(addr); ip != "" {
				return ip
			}
		}
	}

	return "127.0.0.1"
}

func getIPByInterfaceName(name string) string {
	netIf, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	if netIf.Flags&net.FlagUp == 0 || netIf.Flags&net.FlagLoopback != 0 {
		return ""
	}
	addrs, err := netIf.Addrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		if ip := extractIPv4(addr); ip != "" {
			return ip
		}
	}
	return ""
}

func extractIPv4(addr net.Addr) string {
	var ip net.IP
	switch v := addr.(type) {
	case *net.IPNet:
		ip = v.IP
	case *net.IPAddr:
		ip = v.IP
	}
	if ip == nil || ip.IsLoopback() {
		return ""
	}
	ip = ip.To4()
	if ip == nil {
		return ""
	}
	return ip.String()
}
