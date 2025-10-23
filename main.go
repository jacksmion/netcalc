package main

import (
	"fmt"
	"net"
	"strconv"
	"os"
)

// SubnetCalculator 子网计算器结构体
type SubnetCalculator struct {
	Network net.IPNet
}

// NewSubnetCalculator 创建新的子网计算器实例
func NewSubnetCalculator(cidr string) (*SubnetCalculator, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("解析CIDR失败: %v", err)
	}

	// 确保IP地址是网络地址
	ipnet.IP = ip.Mask(ipnet.Mask)

	return &SubnetCalculator{
		Network: *ipnet,
	}, nil
}

// DivideSubnets 将网络划分为指定数量的子网
func (sc *SubnetCalculator) DivideSubnets(count int) ([]net.IPNet, error) {
	// 检查子网数量是否有效
	if count <= 0 {
		return nil, fmt.Errorf("子网数量必须大于0，当前值: %d", count)
	}

	// 计算需要的子网位数
	neededBits := 0
	for (1 << neededBits) < count {
		neededBits++
	}

	// 检查是否有足够的位可用于子网划分
	maskOnes, maskBits := sc.Network.Mask.Size()
	if maskOnes+neededBits > maskBits {
		return nil, fmt.Errorf("没有足够的位用于创建%d个子网", count)
	}

	// 检查划分后的子网是否还有可用主机位
	newMaskOnes := maskOnes + neededBits
	if newMaskOnes >= maskBits {
		// 如果没有剩余的主机位，则无法创建有意义的子网
		remainingHostBits := maskBits - newMaskOnes
		if remainingHostBits <= 0 {
			return nil, fmt.Errorf("划分后子网将没有可用主机位，无法创建%d个有效的子网", count)
		}
		// 如果主机位少于2位，则只能表示1个主机（不够用）
		if remainingHostBits == 1 {
			return nil, fmt.Errorf("划分后子网只有1个主机位，无法创建%d个有效的子网", count)
		}
	}

	// 创建子网
	subnets := make([]net.IPNet, 0, count)
	networkIP := sc.Network.IP.To4()
	
	for i := 0; i < count; i++ {
		// 创建新的子网
		newSubnet := net.IPNet{
			IP:   make(net.IP, len(networkIP)),
			Mask: net.CIDRMask(newMaskOnes, maskBits),
		}
		copy(newSubnet.IP, networkIP)

		// 计算子网的网络地址
		offset := i << uint(maskBits-newMaskOnes)
		for j := 0; j < len(networkIP); j++ {
			newSubnet.IP[j] = networkIP[j] | byte((offset>>(24-j*8))&0xFF)
		}

		subnets = append(subnets, newSubnet)
	}

	return subnets, nil
}

// GetSubnetInfo 获取子网信息
func (sc *SubnetCalculator) GetSubnetInfo() map[string]string {
	maskOnes, maskBits := sc.Network.Mask.Size()
	hostBits := maskBits - maskOnes
	hostCount := (1 << uint(hostBits)) - 2 // 减去网络地址和广播地址

	info := make(map[string]string)
	info["网络地址"] = sc.Network.IP.String()
	info["子网掩码"] = net.IP(sc.Network.Mask).String()
	info["CIDR"] = sc.Network.String()
	info["可用主机数"] = strconv.Itoa(hostCount)
	info["第一个可用IP"] = incrementIP(sc.Network.IP).String()
	info["最后一个可用IP"] = decrementIP(lastIP(sc.Network)).String()
	info["广播地址"] = lastIP(sc.Network).String()

	return info
}

// incrementIP 获取下一个IP地址
func incrementIP(ip net.IP) net.IP {
	ipv4 := ip.To4()
	if ipv4 == nil {
		return ip
	}

	nextIP := make(net.IP, len(ipv4))
	copy(nextIP, ipv4)
	for i := len(nextIP) - 1; i >= 0; i-- {
		nextIP[i]++
		if nextIP[i] != 0 {
			break
		}
	}
	return nextIP
}

// decrementIP 获取前一个IP地址
func decrementIP(ip net.IP) net.IP {
	ipv4 := ip.To4()
	if ipv4 == nil {
		return ip
	}

	prevIP := make(net.IP, len(ipv4))
	copy(prevIP, ipv4)
	for i := len(prevIP) - 1; i >= 0; i-- {
		if prevIP[i] == 0 {
			prevIP[i] = 255
		} else {
			prevIP[i]--
			break
		}
	}
	return prevIP
}

// lastIP 获取网络中的最后一个IP地址（广播地址）
func lastIP(network net.IPNet) net.IP {
	ipv4 := network.IP.To4()
	if ipv4 == nil {
		return network.IP
	}

	mask := network.Mask
	lastIP := make(net.IP, len(ipv4))
	for i := 0; i < len(ipv4); i++ {
		lastIP[i] = ipv4[i] | ^mask[i]
	}
	return lastIP
}

func main() {
	// 从命令行参数获取网段和子网个数
	if len(os.Args) < 2 {
		fmt.Println("用法: calc_net <CIDR> [子网个数]")
		fmt.Println("示例: calc_net 10.10.0.0/16 4")
		return
	}
	cidr := os.Args[1]
	subnetCount := 4 // 默认值
	var err error
	if len(os.Args) >= 3 {
		subnetCount, err = strconv.Atoi(os.Args[2])
		if err != nil || subnetCount <= 0 {
			fmt.Println("错误: 子网个数必须是正整数")
			return
		}
	}
	calc, err := NewSubnetCalculator(cidr)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	// 获取子网信息
	info := calc.GetSubnetInfo()
	fmt.Println("网络信息:")
	for k, v := range info {
		fmt.Printf("%s: %s\n", k, v)
	}

	// 划分子网
	subnets, err := calc.DivideSubnets(subnetCount)
	if err != nil {
		fmt.Printf("划分子网错误: %v\n", err)
		return
	}

	fmt.Printf("\n划分为%d个子网:\n", subnetCount)
	for i, subnet := range subnets {
		fmt.Printf("子网 %d: %s\n", i+1, subnet.String())
	}
}