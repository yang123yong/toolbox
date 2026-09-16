package netip

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PublicIPResult 是公网 IP 查询的结果。
type PublicIPResult struct {
	IP        string `json:"ip"`        // 公网 IP
	Location  string `json:"location"`  // 地理位置
	ISP       string `json:"isp"`       // 运营商 / ASN
	Provider  string `json:"provider"`  // 数据源
	QueryTime string `json:"queryTime"` // 查询时间
	Text      string `json:"text"`      // 格式化的展示文本
}

// GetPublicIP 查询当前机器的公网 IP 及地理位置。
func GetPublicIP(ctx context.Context) (PublicIPResult, error) {
	// 设置 6 秒整体超时
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	// 依次尝试可靠的公网 IP 查询 API
	if result, err := queryIPAPI(ctx); err == nil && result.IP != "" {
		return result, nil
	}

	if result, err := queryIPInfo(ctx); err == nil && result.IP != "" {
		return result, nil
	}

	if result, err := queryIPify(ctx); err == nil && result.IP != "" {
		return result, nil
	}

	return PublicIPResult{}, fmt.Errorf("公网 IP 查询失败，请检查网络连接")
}

// 1. ip-api.com
func queryIPAPI(ctx context.Context) (PublicIPResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://ip-api.com/json/?lang=zh-CN", nil)
	if err != nil {
		return PublicIPResult{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Toolbox)")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return PublicIPResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return PublicIPResult{}, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var data struct {
		Query      string `json:"query"`
		Status     string `json:"status"`
		Country    string `json:"country"`
		RegionName string `json:"regionName"`
		City       string `json:"city"`
		Isp        string `json:"isp"`
		Org        string `json:"org"`
		As         string `json:"as"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return PublicIPResult{}, err
	}
	if data.Status != "success" || data.Query == "" {
		return PublicIPResult{}, fmt.Errorf("invalid response")
	}

	locParts := make([]string, 0, 3)
	if data.Country != "" {
		locParts = append(locParts, data.Country)
	}
	if data.RegionName != "" && data.RegionName != data.Country {
		locParts = append(locParts, data.RegionName)
	}
	if data.City != "" && data.City != data.RegionName {
		locParts = append(locParts, data.City)
	}
	location := strings.Join(locParts, " ")
	if location == "" {
		location = "未知"
	}

	isp := data.Isp
	if data.As != "" && !strings.Contains(isp, data.As) {
		if isp != "" {
			isp += " (" + data.As + ")"
		} else {
			isp = data.As
		}
	}
	if isp == "" {
		isp = "未知"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	res := PublicIPResult{
		IP:        data.Query,
		Location:  location,
		ISP:       isp,
		Provider:  "ip-api.com",
		QueryTime: now,
	}
	res.Text = formatPublicIPResult(res)
	return res, nil
}

// 2. ipinfo.io
func queryIPInfo(ctx context.Context) (PublicIPResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://ipinfo.io/json", nil)
	if err != nil {
		return PublicIPResult{}, err
	}
	req.Header.Set("User-Agent", "curl/7.68.0")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return PublicIPResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return PublicIPResult{}, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var data struct {
		IP      string `json:"ip"`
		City    string `json:"city"`
		Region  string `json:"region"`
		Country string `json:"country"`
		Org     string `json:"org"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return PublicIPResult{}, err
	}
	if data.IP == "" {
		return PublicIPResult{}, fmt.Errorf("empty ip")
	}

	locParts := make([]string, 0, 3)
	if data.Country != "" {
		locParts = append(locParts, data.Country)
	}
	if data.Region != "" {
		locParts = append(locParts, data.Region)
	}
	if data.City != "" {
		locParts = append(locParts, data.City)
	}
	location := strings.Join(locParts, " ")
	if location == "" {
		location = "未知"
	}

	isp := data.Org
	if isp == "" {
		isp = "未知"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	res := PublicIPResult{
		IP:        data.IP,
		Location:  location,
		ISP:       isp,
		Provider:  "ipinfo.io",
		QueryTime: now,
	}
	res.Text = formatPublicIPResult(res)
	return res, nil
}

// 3. ipify.org
func queryIPify(ctx context.Context) (PublicIPResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.ipify.org?format=json", nil)
	if err != nil {
		return PublicIPResult{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return PublicIPResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return PublicIPResult{}, err
	}

	var data struct {
		IP string `json:"ip"`
	}
	if err := json.Unmarshal(body, &data); err != nil || data.IP == "" {
		return PublicIPResult{}, fmt.Errorf("invalid json")
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	res := PublicIPResult{
		IP:        data.IP,
		Location:  "未知",
		ISP:       "未知",
		Provider:  "ipify.org",
		QueryTime: now,
	}
	res.Text = formatPublicIPResult(res)
	return res, nil
}

func formatPublicIPResult(res PublicIPResult) string {
	var sb strings.Builder
	sb.WriteString("==================================================\n")
	sb.WriteString("                 我的公网 IP 查询结果\n")
	sb.WriteString("==================================================\n")
	fmt.Fprintf(&sb, "  公网 IP    : %s\n", res.IP)
	fmt.Fprintf(&sb, "  地理位置   : %s\n", res.Location)
	fmt.Fprintf(&sb, "  网络运营商 : %s\n", res.ISP)
	fmt.Fprintf(&sb, "  数据来源   : %s\n", res.Provider)
	fmt.Fprintf(&sb, "  查询时间   : %s\n", res.QueryTime)
	sb.WriteString("==================================================")
	return sb.String()
}
