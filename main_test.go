package main

import (
	"net"
	"testing"
)

func TestNewSubnetCalculator(t *testing.T) {
	tests := []struct {
		name    string
		cidr    string
		wantErr bool
	}{
		{
			name:    "有效的CIDR - /24",
			cidr:    "192.168.1.0/24",
			wantErr: false,
		},
		{
			name:    "有效的CIDR - /16",
			cidr:    "10.0.0.0/16",
			wantErr: false,
		},
		{
			name:    "有效的CIDR - /8",
			cidr:    "172.16.0.0/12",
			wantErr: false,
		},
		{
			name:    "无效的CIDR",
			cidr:    "192.168.1.1/33",
			wantErr: true,
		},
		{
			name:    "无效的IP格式",
			cidr:    "256.256.256.256/24",
			wantErr: true,
		},
		{
			name:    "缺少掩码",
			cidr:    "192.168.1.1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := NewSubnetCalculator(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSubnetCalculator() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && calc == nil {
				t.Error("NewSubnetCalculator() returned nil calculator for valid input")
			}
		})
	}
}

func TestSubnetCalculator_DivideSubnets(t *testing.T) {
	calc, err := NewSubnetCalculator("192.168.1.0/24")
	if err != nil {
		t.Fatalf("Failed to create calculator: %v", err)
	}

	tests := []struct {
		name      string
		count     int
		wantErr   bool
		wantCount int
	}{
		{
			name:      "划分为2个子网",
			count:     2,
			wantErr:   false,
			wantCount: 2,
		},
		{
			name:      "划分为4个子网",
			count:     4,
			wantErr:   false,
			wantCount: 4,
		},
		{
			name:      "划分为8个子网",
			count:     8,
			wantErr:   false,
			wantCount: 8,
		},
		{
			name:      "划分为16个子网",
			count:     16,
			wantErr:   false,
			wantCount: 16,
		},
		{
			name:      "无效的子网数量",
			count:     0,
			wantErr:   true,
			wantCount: 0,
		},
		{
			name:      "过多的子网数量",
			count:     1000,
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subnets, err := calc.DivideSubnets(tt.count)
			if (err != nil) != tt.wantErr {
				t.Errorf("DivideSubnets() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(subnets) != tt.wantCount {
				t.Errorf("DivideSubnets() got %d subnets, want %d", len(subnets), tt.wantCount)
			}
		})
	}
}

func TestSubnetCalculator_GetSubnetInfo(t *testing.T) {
	calc, err := NewSubnetCalculator("192.168.1.0/24")
	if err != nil {
		t.Fatalf("Failed to create calculator: %v", err)
	}

	info := calc.GetSubnetInfo()

	// 检查必需的信息字段
	requiredFields := []string{
		"网络地址",
		"子网掩码",
		"CIDR",
		"可用主机数",
		"第一个可用IP",
		"最后一个可用IP",
		"广播地址",
	}

	for _, field := range requiredFields {
		if _, exists := info[field]; !exists {
			t.Errorf("GetSubnetInfo() missing required field: %s", field)
		}
	}

	// 验证网络地址
	if info["网络地址"] != "192.168.1.0" {
		t.Errorf("GetSubnetInfo() 网络地址 = %s, want 192.168.1.0", info["网络地址"])
	}

	// 验证子网掩码
	if info["子网掩码"] != "255.255.255.0" {
		t.Errorf("GetSubnetInfo() 子网掩码 = %s, want 255.255.255.0", info["子网掩码"])
	}

	// 验证可用主机数 (/24网络应该有254个可用主机)
	if info["可用主机数"] != "254" {
		t.Errorf("GetSubnetInfo() 可用主机数 = %s, want 254", info["可用主机数"])
	}

	// 验证第一个可用IP
	if info["第一个可用IP"] != "192.168.1.1" {
		t.Errorf("GetSubnetInfo() 第一个可用IP = %s, want 192.168.1.1", info["第一个可用IP"])
	}

	// 验证最后一个可用IP
	if info["最后一个可用IP"] != "192.168.1.254" {
		t.Errorf("GetSubnetInfo() 最后一个可用IP = %s, want 192.168.1.254", info["最后一个可用IP"])
	}

	// 验证广播地址
	if info["广播地址"] != "192.168.1.255" {
		t.Errorf("GetSubnetInfo() 广播地址 = %s, want 192.168.1.255", info["广播地址"])
	}
}

func TestIncrementIP(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "普通IP递增",
			input:    "192.168.1.1",
			expected: "192.168.1.2",
		},
		{
			name:     "IP地址末尾递增",
			input:    "192.168.1.254",
			expected: "192.168.1.255",
		},
		{
			name:     "IP地址进位",
			input:    "192.168.1.255",
			expected: "192.168.2.0",
		},
		{
			name:     "网络地址递增",
			input:    "192.168.1.0",
			expected: "192.168.1.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.input)
			result := incrementIP(ip)
			if result.String() != tt.expected {
				t.Errorf("incrementIP(%s) = %s, want %s", tt.input, result.String(), tt.expected)
			}
		})
	}
}

func TestDecrementIP(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "普通IP递减",
			input:    "192.168.1.2",
			expected: "192.168.1.1",
		},
		{
			name:     "IP地址末尾递减",
			input:    "192.168.1.1",
			expected: "192.168.1.0",
		},
		{
			name:     "IP地址借位",
			input:    "192.168.2.0",
			expected: "192.168.1.255",
		},
		{
			name:     "广播地址递减",
			input:    "192.168.1.255",
			expected: "192.168.1.254",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.input)
			result := decrementIP(ip)
			if result.String() != tt.expected {
				t.Errorf("decrementIP(%s) = %s, want %s", tt.input, result.String(), tt.expected)
			}
		})
	}
}

func TestLastIP(t *testing.T) {
	tests := []struct {
		name     string
		network  string
		expected string
	}{
		{
			name:     "/24网络广播地址",
			network:  "192.168.1.0/24",
			expected: "192.168.1.255",
		},
		{
			name:     "/16网络广播地址",
			network:  "192.168.0.0/16",
			expected: "192.168.255.255",
		},
		{
			name:     "/8网络广播地址",
			network:  "10.0.0.0/8",
			expected: "10.255.255.255",
		},
		{
			name:     "/30网络广播地址",
			network:  "192.168.1.0/30",
			expected: "192.168.1.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, network, err := net.ParseCIDR(tt.network)
			if err != nil {
				t.Fatalf("Failed to parse network %s: %v", tt.network, err)
			}
			result := lastIP(*network)
			if result.String() != tt.expected {
				t.Errorf("lastIP(%s) = %s, want %s", tt.network, result.String(), tt.expected)
			}
		})
	}
}

func TestSubnetCalculator_DivideSubnets_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		cidr    string
		count   int
		wantErr bool
	}{
		{
			name:    "小网络划分过多子网",
			cidr:    "192.168.1.0/30",
			count:   4,
			wantErr: true,
		},
		{
			name:    "单个主机网络",
			cidr:    "192.168.1.1/32",
			count:   2,
			wantErr: true,
		},
		{
			name:    "大网络划分",
			cidr:    "10.0.0.0/8",
			count:   256,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := NewSubnetCalculator(tt.cidr)
			if err != nil {
				t.Fatalf("Failed to create calculator: %v", err)
			}

			_, err = calc.DivideSubnets(tt.count)
			if (err != nil) != tt.wantErr {
				t.Errorf("DivideSubnets() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSubnetCalculator_GetSubnetInfo_DifferentNetworks(t *testing.T) {
	tests := []struct {
		name           string
		cidr           string
		expectedHosts  string
		expectedMask   string
	}{
		{
			name:          "/24网络",
			cidr:          "192.168.1.0/24",
			expectedHosts: "254",
			expectedMask:  "255.255.255.0",
		},
		{
			name:          "/16网络",
			cidr:          "10.0.0.0/16",
			expectedHosts: "65534",
			expectedMask:  "255.255.0.0",
		},
		{
			name:          "/8网络",
			cidr:          "172.16.0.0/8",
			expectedHosts: "16777214",
			expectedMask:  "255.0.0.0",
		},
		{
			name:          "/30网络",
			cidr:          "192.168.1.0/30",
			expectedHosts: "2",
			expectedMask:  "255.255.255.252",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := NewSubnetCalculator(tt.cidr)
			if err != nil {
				t.Fatalf("Failed to create calculator: %v", err)
			}

			info := calc.GetSubnetInfo()
			if info["可用主机数"] != tt.expectedHosts {
				t.Errorf("GetSubnetInfo() 可用主机数 = %s, want %s", info["可用主机数"], tt.expectedHosts)
			}
			if info["子网掩码"] != tt.expectedMask {
				t.Errorf("GetSubnetInfo() 子网掩码 = %s, want %s", info["子网掩码"], tt.expectedMask)
			}
		})
	}
}

// 基准测试
func BenchmarkNewSubnetCalculator(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := NewSubnetCalculator("192.168.1.0/24")
		if err != nil {
			b.Fatalf("Failed to create calculator: %v", err)
		}
	}
}

func BenchmarkDivideSubnets(b *testing.B) {
	calc, err := NewSubnetCalculator("192.168.1.0/24")
	if err != nil {
		b.Fatalf("Failed to create calculator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := calc.DivideSubnets(4)
		if err != nil {
			b.Fatalf("Failed to divide subnets: %v", err)
		}
	}
}

func BenchmarkGetSubnetInfo(b *testing.B) {
	calc, err := NewSubnetCalculator("192.168.1.0/24")
	if err != nil {
		b.Fatalf("Failed to create calculator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calc.GetSubnetInfo()
	}
}
