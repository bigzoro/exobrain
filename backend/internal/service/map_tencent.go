package service

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// TencentMapService 腾讯地图服务实现
type TencentMapService struct {
	apiKey string
	client *http.Client
}

// NewTencentMapService 创建腾讯地图服务
func NewTencentMapService(apiKey string) *TencentMapService {
	return &TencentMapService{
		apiKey: apiKey,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *TencentMapService) GetProvider() string {
	return "tencent"
}

// generateSignature 生成腾讯地图API签名
func (t *TencentMapService) generateSignature(params url.Values) string {
	// 腾讯地图签名算法：对参数排序后拼接，加上key，然后MD5
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sig" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(params.Get(k))
		sb.WriteString("&")
	}
	sb.WriteString("key=")
	sb.WriteString(t.apiKey)
	
	hash := md5.Sum([]byte(sb.String()))
	return fmt.Sprintf("%x", hash)
}

// Geocode 地理编码：根据地址获取经纬度
func (t *TencentMapService) Geocode(ctx context.Context, address string) (*Location, error) {
	if t.apiKey == "" {
		return nil, fmt.Errorf("腾讯地图 API Key 未配置")
	}
	
	apiURL := "https://apis.map.qq.com/ws/geocoder/v1/"
	params := url.Values{}
	params.Set("address", address)
	params.Set("key", t.apiKey)
	
	// 生成签名
	sig := t.generateSignature(params)
	params.Set("sig", sig)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求腾讯地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status int `json:"status"`
		Result struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"result"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("腾讯地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	return &Location{
		Latitude:  result.Result.Location.Lat,
		Longitude: result.Result.Location.Lng,
		Address:   address,
	}, nil
}

// ReverseGeocode 逆地理编码：根据经纬度获取地址
func (t *TencentMapService) ReverseGeocode(ctx context.Context, lat, lon float64) (*GeocodeResult, error) {
	if t.apiKey == "" {
		return nil, fmt.Errorf("腾讯地图 API Key 未配置")
	}
	
	apiURL := "https://apis.map.qq.com/ws/geocoder/v1/"
	params := url.Values{}
	params.Set("location", fmt.Sprintf("%f,%f", lat, lon))
	params.Set("key", t.apiKey)
	params.Set("get_poi", "1")
	
	// 生成签名
	sig := t.generateSignature(params)
	params.Set("sig", sig)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求腾讯地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status int `json:"status"`
		Result struct {
			Address       string `json:"address"`
			AddressComponent struct {
				Province     string `json:"province"`
				City         string `json:"city"`
				District     string `json:"district"`
				Street       string `json:"street"`
				StreetNumber string `json:"street_number"`
			} `json:"address_component"`
			FormattedAddresses struct {
				Recommend string `json:"recommend"`
			} `json:"formatted_addresses"`
		} `json:"result"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("腾讯地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	formatted := result.Result.FormattedAddresses.Recommend
	if formatted == "" {
		formatted = result.Result.Address
	}
	
	return &GeocodeResult{
		Address:      formatted,
		Province:     result.Result.AddressComponent.Province,
		City:         result.Result.AddressComponent.City,
		District:     result.Result.AddressComponent.District,
		Street:       result.Result.AddressComponent.Street,
		StreetNumber: result.Result.AddressComponent.StreetNumber,
		Formatted:    formatted,
	}, nil
}

// SearchPlace 地点搜索
func (t *TencentMapService) SearchPlace(ctx context.Context, keyword string, location *Location, radius int) ([]Place, error) {
	if t.apiKey == "" {
		return nil, fmt.Errorf("腾讯地图 API Key 未配置")
	}
	
	apiURL := "https://apis.map.qq.com/ws/place/v1/search"
	params := url.Values{}
	params.Set("keyword", keyword)
	params.Set("key", t.apiKey)
	
	if location != nil {
		params.Set("boundary", fmt.Sprintf("nearby(%f,%f,%d)", location.Latitude, location.Longitude, radius))
	}
	params.Set("page_size", "20")
	params.Set("page_index", "1")
	
	// 生成签名
	sig := t.generateSignature(params)
	params.Set("sig", sig)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求腾讯地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status int `json:"status"`
		Data   struct {
			Count int `json:"count"`
			Data  []struct {
				ID       string `json:"id"`
				Title    string `json:"title"`
				Address  string `json:"address"`
				Location struct {
					Lat float64 `json:"lat"`
					Lng float64 `json:"lng"`
				} `json:"location"`
				Distance float64 `json:"_distance"`
				Category string  `json:"category"`
				Tel      string  `json:"tel"`
			} `json:"data"`
		} `json:"data"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("腾讯地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	places := make([]Place, 0, len(result.Data.Data))
	for _, p := range result.Data.Data {
		places = append(places, Place{
			ID:    p.ID,
			Name:  p.Title,
			Address: p.Address,
			Location: Location{
				Latitude:  p.Location.Lat,
				Longitude: p.Location.Lng,
			},
			Distance: p.Distance,
			Type:     p.Category,
			Phone:    p.Tel,
		})
	}
	
	return places, nil
}

// RoutePlanning 路线规划
func (t *TencentMapService) RoutePlanning(ctx context.Context, origin, destination *Location, mode RouteMode) (*Route, error) {
	if t.apiKey == "" {
		return nil, fmt.Errorf("腾讯地图 API Key 未配置")
	}
	
	if origin == nil || destination == nil {
		return nil, fmt.Errorf("起点和终点不能为空")
	}
	
	// 腾讯地图路线规划API
	var apiURL string
	switch mode {
	case RouteModeDriving:
		apiURL = "https://apis.map.qq.com/ws/direction/v1/driving"
	case RouteModeWalking:
		apiURL = "https://apis.map.qq.com/ws/direction/v1/walking"
	case RouteModeTransit:
		apiURL = "https://apis.map.qq.com/ws/direction/v1/transit"
	case RouteModeRiding:
		apiURL = "https://apis.map.qq.com/ws/direction/v1/bicycling"
	default:
		apiURL = "https://apis.map.qq.com/ws/direction/v1/driving"
	}
	
	params := url.Values{}
	params.Set("from", fmt.Sprintf("%f,%f", origin.Latitude, origin.Longitude))
	params.Set("to", fmt.Sprintf("%f,%f", destination.Latitude, destination.Longitude))
	params.Set("key", t.apiKey)
	
	// 生成签名
	sig := t.generateSignature(params)
	params.Set("sig", sig)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求腾讯地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status int `json:"status"`
		Result struct {
			Routes []struct {
				Distance float64 `json:"distance"`
				Duration int     `json:"duration"`
				Steps    []struct {
					Instruction string  `json:"instruction"`
					Distance    float64 `json:"distance"`
					Duration    int     `json:"duration"`
					Polyline    string  `json:"polyline"`
				} `json:"steps"`
			} `json:"routes"`
		} `json:"result"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("腾讯地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	if len(result.Result.Routes) == 0 {
		return nil, fmt.Errorf("未找到路线")
	}
	
	route := result.Result.Routes[0]
	steps := make([]Step, 0, len(route.Steps))
	for _, s := range route.Steps {
		steps = append(steps, Step{
			Instruction: s.Instruction,
			Distance:    s.Distance,
			Duration:    s.Duration,
		})
	}
	
	return &Route{
		Distance: route.Distance,
		Duration: route.Duration,
		Steps:    steps,
		Mode:     mode,
	}, nil
}

// NearbySearch 周边搜索
func (t *TencentMapService) NearbySearch(ctx context.Context, location *Location, keyword string, radius int) ([]Place, error) {
	if location == nil {
		return nil, fmt.Errorf("位置不能为空")
	}
	
	// 使用地点搜索接口，传入位置和半径
	return t.SearchPlace(ctx, keyword, location, radius)
}

