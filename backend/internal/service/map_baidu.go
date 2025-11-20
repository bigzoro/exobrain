package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// BaiduMapService 百度地图服务实现
type BaiduMapService struct {
	apiKey string
	client *http.Client
}

// NewBaiduMapService 创建百度地图服务
func NewBaiduMapService(apiKey string) *BaiduMapService {
	return &BaiduMapService{
		apiKey: apiKey,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (b *BaiduMapService) GetProvider() string {
	return "baidu"
}

// Geocode 地理编码：根据地址获取经纬度
func (b *BaiduMapService) Geocode(ctx context.Context, address string) (*Location, error) {
	if b.apiKey == "" {
		return nil, fmt.Errorf("百度地图 API Key 未配置")
	}
	
	apiURL := "https://api.map.baidu.com/geocoding/v3/"
	params := url.Values{}
	params.Set("ak", b.apiKey)
	params.Set("output", "json")
	params.Set("address", address)
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求百度地图API失败: %v", err)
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
		return nil, fmt.Errorf("百度地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	return &Location{
		Latitude:  result.Result.Location.Lat,
		Longitude: result.Result.Location.Lng,
		Address:   address,
	}, nil
}

// ReverseGeocode 逆地理编码：根据经纬度获取地址
func (b *BaiduMapService) ReverseGeocode(ctx context.Context, lat, lon float64) (*GeocodeResult, error) {
	if b.apiKey == "" {
		return nil, fmt.Errorf("百度地图 API Key 未配置")
	}
	
	apiURL := fmt.Sprintf("https://api.map.baidu.com/reverse_geocoding/v3/?ak=%s&output=json&coordtype=wgs84ll&location=%f,%f",
		b.apiKey, lat, lon)
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求百度地图API失败: %v", err)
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
			FormattedAddress string `json:"formatted_address"`
			AddressComponent struct {
				Province     string `json:"province"`
				City         string `json:"city"`
				District     string `json:"district"`
				Street       string `json:"street"`
				StreetNumber string `json:"street_number"`
			} `json:"addressComponent"`
		} `json:"result"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("百度地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	return &GeocodeResult{
		Address:      result.Result.FormattedAddress,
		Province:     result.Result.AddressComponent.Province,
		City:         result.Result.AddressComponent.City,
		District:     result.Result.AddressComponent.District,
		Street:       result.Result.AddressComponent.Street,
		StreetNumber: result.Result.AddressComponent.StreetNumber,
		Formatted:    result.Result.FormattedAddress,
	}, nil
}

// SearchPlace 地点搜索
func (b *BaiduMapService) SearchPlace(ctx context.Context, keyword string, location *Location, radius int) ([]Place, error) {
	if b.apiKey == "" {
		return nil, fmt.Errorf("百度地图 API Key 未配置")
	}
	
	apiURL := "https://api.map.baidu.com/place/v2/search"
	params := url.Values{}
	params.Set("ak", b.apiKey)
	params.Set("output", "json")
	params.Set("query", keyword)
	
	if location != nil {
		params.Set("location", fmt.Sprintf("%f,%f", location.Latitude, location.Longitude))
		if radius > 0 {
			params.Set("radius", fmt.Sprintf("%d", radius))
		}
	}
	params.Set("page_size", "20")
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求百度地图API失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Status int `json:"status"`
		Results []struct {
			UID         string `json:"uid"`
			Name        string `json:"name"`
			Address     string `json:"address"`
			Location    struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
			Distance    float64 `json:"distance"`
			Detail      int     `json:"detail"`
			DetailInfo  struct {
				Tag string `json:"tag"`
			} `json:"detail_info"`
		} `json:"results"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("百度地图API错误: %s (status: %d)", result.Message, result.Status)
	}
	
	places := make([]Place, 0, len(result.Results))
	for _, r := range result.Results {
		places = append(places, Place{
			ID:       r.UID,
			Name:     r.Name,
			Address:  r.Address,
			Location: Location{
				Latitude:  r.Location.Lat,
				Longitude: r.Location.Lng,
			},
			Distance: r.Distance,
			Type:     r.DetailInfo.Tag,
		})
	}
	
	return places, nil
}

// RoutePlanning 路线规划
func (b *BaiduMapService) RoutePlanning(ctx context.Context, origin, destination *Location, mode RouteMode) (*Route, error) {
	if b.apiKey == "" {
		return nil, fmt.Errorf("百度地图 API Key 未配置")
	}
	
	if origin == nil || destination == nil {
		return nil, fmt.Errorf("起点和终点不能为空")
	}
	
	// 百度地图路线规划API
	var apiURL string
	switch mode {
	case RouteModeDriving:
		apiURL = "https://api.map.baidu.com/direction/v2/driving"
	case RouteModeWalking:
		apiURL = "https://api.map.baidu.com/direction/v2/walking"
	case RouteModeTransit:
		apiURL = "https://api.map.baidu.com/direction/v2/transit"
	case RouteModeRiding:
		apiURL = "https://api.map.baidu.com/direction/v2/riding"
	default:
		apiURL = "https://api.map.baidu.com/direction/v2/driving"
	}
	
	params := url.Values{}
	params.Set("ak", b.apiKey)
	params.Set("output", "json")
	params.Set("origin", fmt.Sprintf("%f,%f", origin.Latitude, origin.Longitude))
	params.Set("destination", fmt.Sprintf("%f,%f", destination.Latitude, destination.Longitude))
	params.Set("coord_type", "wgs84ll")
	
	fullURL := apiURL + "?" + params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求百度地图API失败: %v", err)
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
					Distance    float64 `json:"distance"`
					Duration    int     `json:"duration"`
					Instruction string   `json:"instruction"`
					Path        string   `json:"path"`
				} `json:"steps"`
			} `json:"routes"`
		} `json:"result"`
		Message string `json:"message"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	
	if result.Status != 0 {
		return nil, fmt.Errorf("百度地图API错误: %s (status: %d)", result.Message, result.Status)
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
func (b *BaiduMapService) NearbySearch(ctx context.Context, location *Location, keyword string, radius int) ([]Place, error) {
	if location == nil {
		return nil, fmt.Errorf("位置不能为空")
	}
	
	// 使用地点搜索接口，传入位置和半径
	return b.SearchPlace(ctx, keyword, location, radius)
}

