package ipgeo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MexChina/arch/logger"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var (
	instance *IPGeo
	once     sync.Once
	initErr  error
)

// IPGeo IP地理位置查询服务
type IPGeo struct {
	searcher *xdb.Searcher
	vIndex   []byte
	mu       sync.RWMutex
}

// IpInfo 封装IP信息
type IpInfo struct {
	Country string `json:"country"`
	Region  string `json:"region"`
	City    string `json:"city"`
	ISP     string `json:"isp"`
	IP      string `json:"ip"`
	Source  string `json:"source"` // 数据来源: local/api
}

const (
	DBPath = "etc/ip2region_v4.xdb"
	// APIURL 外网API地址（不传IP参数，让API自动检测）
	APIURL = "http://ip-api.com/json/?lang=zh-CN"
	// APITimeout API请求超时时间
	APITimeout = 3 * time.Second
)

// New 创建新的IPGeo实例
func New() (*IPGeo, error) {
	// 1. 从 dbPath 加载 VectorIndex 缓存
	vIndex, err := xdb.LoadVectorIndexFromFile(DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load vector index from %s: %w", DBPath, err)
	}

	// 2. 用全局的 vIndex 创建带 VectorIndex 缓存的查询对象
	searcher, err := xdb.NewWithVectorIndex(xdb.IPv4, DBPath, vIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to create searcher with vector index: %w", err)
	}

	return &IPGeo{
		searcher: searcher,
		vIndex:   vIndex,
	}, nil
}

// GetInstance 获取单例实例
func GetInstance() (*IPGeo, error) {
	once.Do(func() {
		instance, initErr = New()
	})
	return instance, initErr
}

// Close 关闭资源
func (i *IPGeo) Close() {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.searcher != nil {
		i.searcher.Close()
		i.searcher = nil
	}
	i.vIndex = nil
}

// Query 智能查询IP信息
func (i *IPGeo) Query(ip string) (*IpInfo, error) {
	if i.searcher == nil {
		return nil, errors.New("ipgeo not initialized")
	}

	// 验证IP格式
	if !isValidIP(ip) {
		return nil, fmt.Errorf("invalid IP address: %s", ip)
	}

	// 内网或本地IP都使用外网API查询（不传IP参数，让API检测服务器公网IP）
	if isInternalIP(ip) {
		return i.queryByAPI()
	}

	// 公网IP，使用本地数据库查询
	return i.queryByLocal(ip)
}

// queryByLocal 使用本地数据库查询
func (i *IPGeo) queryByLocal(ip string) (*IpInfo, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	region, err := i.searcher.SearchByStr(ip)
	if err != nil {
		return nil, fmt.Errorf("local database query failed: %w", err)
	}

	info, err := parseRegion(region, ip)
	if err != nil {
		return nil, err
	}

	info.Source = "local"
	return info, nil
}

// queryByAPI 使用外网API查询（不传IP参数，自动检测服务器公网IP）
func (i *IPGeo) queryByAPI() (*IpInfo, error) {
	client := &http.Client{Timeout: APITimeout}

	resp, err := client.Get(APIURL)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read API response: %w", err)
	}

	var apiResponse struct {
		Status     string `json:"status"`
		Country    string `json:"country"`
		RegionName string `json:"regionName"`
		City       string `json:"city"`
		ISP        string `json:"isp"`
		Query      string `json:"query"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	if apiResponse.Status != "success" {
		return nil, fmt.Errorf("API query failed with status: %s", apiResponse.Status)
	}

	return &IpInfo{
		Country: apiResponse.Country,
		Region:  apiResponse.RegionName,
		City:    apiResponse.City,
		ISP:     apiResponse.ISP,
		IP:      apiResponse.Query,
		Source:  "api",
	}, nil
}

// parseRegion 解析region字符串
func parseRegion(region, ip string) (*IpInfo, error) {
	parts := strings.Split(region, "|")

	// 清理数据：将 "0" 替换为空字符串
	for i := range parts {
		if parts[i] == "0" {
			parts[i] = ""
		}
	}

	switch len(parts) {
	case 4:
		// 格式：国家|省份|城市|ISP
		return &IpInfo{
			Country: parts[0],
			Region:  parts[1],
			City:    parts[2],
			ISP:     parts[3],
			IP:      ip,
		}, nil
	case 5:
		// 格式：国家|区域|省份|城市|ISP
		return &IpInfo{
			Country: parts[0],
			Region:  parts[2],
			City:    parts[3],
			ISP:     parts[4],
			IP:      ip,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported region format: %s (parts: %d)", region, len(parts))
	}
}

// GetFormattedAddress 获取格式化地址
func (i *IPGeo) GetFormattedAddress(ip string) (string, string) {
	info, err := i.Query(ip)
	if err != nil {
		logger.Errorf("ipgeo error:%v", err)
		return ip, "未知地址"
	}

	return info.IP, formatAddress(info)
}

// GetAddressParts 获取地址各部分
func (i *IPGeo) GetAddressParts(ip string) map[string]string {
	info, err := i.Query(ip)
	if err != nil {
		logger.Errorf("GetAddressParts query error%v", err)
		return map[string]string{
			"country": "未知",
			"region":  "未知",
			"city":    "未知",
			"isp":     "未知",
			"full":    "未知地址",
			"source":  "error",
		}
	}

	return map[string]string{
		"country": info.Country,
		"region":  info.Region,
		"city":    info.City,
		"isp":     info.ISP,
		"full":    formatAddress(info),
		"source":  info.Source,
	}
}

// 判断是否为内网IP（包括本地IP）
func isInternalIP(ip string) bool {
	return isSpecialLocalIP(ip) || isPrivateIP(ip)
}

// 判断是否为特殊本地IP
func isSpecialLocalIP(ip string) bool {
	return ip == "127.0.0.1" || ip == "::1" || ip == "localhost" || ip == "0.0.0.0"
}

// 判断是否为内网IP段
func isPrivateIP(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}

	// 10.0.0.0/8
	if parts[0] == "10" {
		return true
	}

	// 172.16.0.0/12
	if parts[0] == "172" {
		if second, err := parseInt(parts[1]); err == nil {
			return second >= 16 && second <= 31
		}
	}

	// 192.168.0.0/16
	if parts[0] == "192" && parts[1] == "168" {
		return true
	}

	return false
}

// 格式化地址信息
func formatAddress(info *IpInfo) string {
	parts := make([]string, 0, 4)

	// 国家 - 如果是中国，不显示国家
	if info.Country != "" && info.Country != "保留地址" && info.Country != "中国" {
		parts = append(parts, info.Country)
	}

	// 省份/地区
	if info.Region != "" {
		parts = append(parts, info.Region)
	}

	// 城市
	if info.City != "" && info.City != info.Region {
		parts = append(parts, info.City)
	}

	// ISP
	if info.ISP != "" {
		parts = append(parts, info.ISP)
	}

	if len(parts) == 0 {
		return "未知地址"
	}

	return strings.Join(parts, "|")
}

// 辅助函数：字符串转整数
func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// 验证IP地址格式
func isValidIP(ip string) bool {
	if ip == "" {
		return false
	}

	// 简单的IPv4格式验证
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}

	for _, part := range parts {
		if len(part) == 0 || len(part) > 3 {
			return false
		}
		if num, err := parseInt(part); err != nil || num < 0 || num > 255 {
			return false
		}
	}

	return true
}

// 包级便捷函数

// Init 初始化服务
func Init() error {
	_, err := GetInstance()
	return err
}

// ToAddress IP地址转换（便捷函数）
func ToAddress(ip string) (string, string) {
	instance, err := GetInstance()
	if err != nil {
		return ip, "服务未初始化"
	}
	return instance.GetFormattedAddress(ip)
}

// ToAddressParts 获取地址各部分（便捷函数）
func ToAddressParts(ip string) map[string]string {
	instance, err := GetInstance()
	if err != nil {
		return map[string]string{
			"country": "服务未初始化",
			"region":  "服务未初始化",
			"city":    "服务未初始化",
			"isp":     "服务未初始化",
			"full":    "服务未初始化",
			"source":  "error",
		}
	}
	return instance.GetAddressParts(ip)
}

// IsInternalIP 判断是否为内网IP（便捷函数）
func IsInternalIP(ip string) bool {
	return isInternalIP(ip)
}
