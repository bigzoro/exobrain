package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AmapService 高德地图服务实现
type AmapService struct {
	apiKey string
	client *http.Client
}

// NewAmapService 创建高德地图服务
func NewAmapService(apiKey string) *AmapService {
	return &AmapService{
		apiKey: apiKey,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (a *AmapService) GetProvider() string {
	return "amap"
}

// Geocode 地理编码：根据地址获取经纬度
func (a *AmapService) Geocode(ctx context.Context, address string) (*Location, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("高德地图 API Key 未配置")
	}
	
	apiURL := "https://restapi.amap.com/v3/geocode/geo"
	params := url.Values{}
	params.Set("key", a.apiKey)
	params.Set("output", "json")
	params.Set("address", address)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		InfoCode string `json:"infocode"`
		Geocodes []struct {
			Location string `json:"location"` // 格式：经度,纬度
		} `json:"geocodes"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != "1" {
		return nil, fmt.Errorf("高德地图API错误: %s (status: %s)", result.Info, result.Status)
	}
	
	if len(result.Geocodes) == 0 {
		return nil, fmt.Errorf("未找到地址对应的位置")
	}
	
	// 解析经纬度（格式：经度,纬度）
	locationStr := result.Geocodes[0].Location
	parts := strings.Split(locationStr, ",")
	if len(parts) != 2 {
		return nil, fmt.Errorf("位置格式错误: %s", locationStr)
	}
	
	var lat, lon float64
	if _, err := fmt.Sscanf(parts[1], "%f", &lat); err != nil {
		return nil, fmt.Errorf("解析纬度失败: %v", err)
	}
	if _, err := fmt.Sscanf(parts[0], "%f", &lon); err != nil {
		return nil, fmt.Errorf("解析经度失败: %v", err)
	}
	
	return &Location{
		Latitude:  lat,
		Longitude: lon,
		Address:   address,
	}, nil
}

// ReverseGeocode 逆地理编码：根据经纬度获取地址
func (a *AmapService) ReverseGeocode(ctx context.Context, lat, lon float64) (*GeocodeResult, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("高德地图 API Key 未配置")
	}
	
	apiURL := "https://restapi.amap.com/v3/geocode/regeo"
	params := url.Values{}
	params.Set("key", a.apiKey)
	params.Set("location", fmt.Sprintf("%f,%f", lon, lat)) // 高德使用 经度,纬度
	params.Set("output", "json")
	params.Set("radius", "1000")
	params.Set("extensions", "all")
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		InfoCode string `json:"infocode"`
		Regeocode struct {
			FormattedAddress string `json:"formatted_address"`
			AddressComponent struct {
				Province     string `json:"province"`
				City         string `json:"city"`
				District     string `json:"district"`
				Township     string `json:"township"`
				StreetNumber struct {
					Street    string `json:"street"`
					Number    string `json:"number"`
					Direction string `json:"direction"`
					Distance  string `json:"distance"`
				} `json:"streetNumber"`
			} `json:"addressComponent"`
		} `json:"regeocode"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != "1" {
		return nil, fmt.Errorf("高德地图API错误: %s (status: %s)", result.Info, result.Status)
	}
	
	addr := result.Regeocode
	street := addr.AddressComponent.StreetNumber.Street
	if street == "" {
		street = addr.AddressComponent.Township
	}
	streetNumber := addr.AddressComponent.StreetNumber.Number
	
	return &GeocodeResult{
		Address:      addr.FormattedAddress,
		Province:     addr.AddressComponent.Province,
		City:         addr.AddressComponent.City,
		District:     addr.AddressComponent.District,
		Street:       street,
		StreetNumber: streetNumber,
		Formatted:    addr.FormattedAddress,
	}, nil
}

// SearchPlace 地点搜索
func (a *AmapService) SearchPlace(ctx context.Context, keyword string, location *Location, radius int) ([]Place, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("高德地图 API Key 未配置")
	}
	
	apiURL := "https://restapi.amap.com/v3/place/text"
	params := url.Values{}
	params.Set("key", a.apiKey)
	params.Set("output", "json")
	params.Set("keywords", keyword)
	
	if location != nil {
		params.Set("location", fmt.Sprintf("%f,%f", location.Longitude, location.Latitude))
		if radius > 0 {
			params.Set("radius", fmt.Sprintf("%d", radius))
		}
	}
	params.Set("offset", "20")
	params.Set("page", "1")
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		InfoCode string `json:"infocode"`
		Pois     []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Address  string `json:"address"`
			Location string `json:"location"` // 经度,纬度
			Distance string `json:"distance"`
			Type     string `json:"type"`
			Tel      string `json:"tel"`
		} `json:"pois"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != "1" {
		return nil, fmt.Errorf("高德地图API错误: %s (status: %s)", result.Info, result.Status)
	}
	
	places := make([]Place, 0, len(result.Pois))
	for _, p := range result.Pois {
		// 解析位置
		locParts := strings.Split(p.Location, ",")
		var lat, lon float64
		if len(locParts) == 2 {
			fmt.Sscanf(locParts[1], "%f", &lat)
			fmt.Sscanf(locParts[0], "%f", &lon)
		}
		
		var distance float64
		fmt.Sscanf(p.Distance, "%f", &distance)
		
		places = append(places, Place{
			ID:    p.ID,
			Name:  p.Name,
			Address: p.Address,
			Location: Location{
				Latitude:  lat,
				Longitude: lon,
			},
			Distance: distance,
			Type:     p.Type,
			Phone:    p.Tel,
		})
	}
	
	return places, nil
}

// RoutePlanning 路线规划
func (a *AmapService) RoutePlanning(ctx context.Context, origin, destination *Location, mode RouteMode) (*Route, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("高德地图 API Key 未配置")
	}
	
	if origin == nil || destination == nil {
		return nil, fmt.Errorf("起点和终点不能为空")
	}
	
	// 高德地图路线规划API
	var apiURL string
	switch mode {
	case RouteModeDriving:
		apiURL = "https://restapi.amap.com/v3/direction/driving"
	case RouteModeWalking:
		apiURL = "https://restapi.amap.com/v3/direction/walking"
	case RouteModeTransit:
		apiURL = "https://restapi.amap.com/v3/direction/transit/integrated"
	case RouteModeRiding:
		apiURL = "https://restapi.amap.com/v4/direction/bicycling"
	default:
		apiURL = "https://restapi.amap.com/v3/direction/driving"
	}
	
	params := url.Values{}
	params.Set("key", a.apiKey)
	params.Set("output", "json")
	params.Set("origin", fmt.Sprintf("%f,%f", origin.Longitude, origin.Latitude))
	params.Set("destination", fmt.Sprintf("%f,%f", destination.Longitude, destination.Latitude))
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	// 高德地图路线规划响应结构（简化处理）
	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		InfoCode string `json:"infocode"`
		Route    struct {
			Paths []struct {
				Distance float64 `json:"distance"`
				Duration int     `json:"duration"`
				Steps    []struct {
					Instruction string  `json:"instruction"`
					Distance    float64 `json:"distance"`
					Duration    int     `json:"duration"`
					Polyline    string  `json:"polyline"`
				} `json:"steps"`
			} `json:"paths"`
		} `json:"route"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != "1" {
		return nil, fmt.Errorf("高德地图API错误: %s (status: %s)", result.Info, result.Status)
	}
	
	if len(result.Route.Paths) == 0 {
		return nil, fmt.Errorf("未找到路线")
	}
	
	path := result.Route.Paths[0]
	steps := make([]Step, 0, len(path.Steps))
	for _, s := range path.Steps {
		steps = append(steps, Step{
			Instruction: s.Instruction,
			Distance:    s.Distance,
			Duration:    s.Duration,
		})
	}
	
	return &Route{
		Distance: path.Distance,
		Duration: path.Duration,
		Steps:    steps,
		Mode:     mode,
	}, nil
}

// NearbySearch 周边搜索
func (a *AmapService) NearbySearch(ctx context.Context, location *Location, keyword string, radius int) ([]Place, error) {
	if location == nil {
		return nil, fmt.Errorf("位置不能为空")
	}
	
	// 使用地点搜索接口，传入位置和半径
	return a.SearchPlace(ctx, keyword, location, radius)
}

