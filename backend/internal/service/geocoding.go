package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"exobrain/backend/internal/config"
)

// GeocodeResult 地理编码结果
type GeocodeResult struct {
	Address     string  `json:"address"`      // 详细地址
	Province    string  `json:"province"`     // 省份
	City        string  `json:"city"`         // 城市
	District    string  `json:"district"`    // 区县
	Street      string  `json:"street"`      // 街道
	StreetNumber string `json:"street_number"` // 门牌号
	Formatted   string  `json:"formatted"`    // 格式化地址（完整地址）
}

// ReverseGeocode 逆地理编码：根据经纬度获取地址
// 保留此函数以保持向后兼容，内部使用新的统一接口
func ReverseGeocode(cfg *config.Config, lat, lon float64) (*GeocodeResult, error) {
	mapService := NewMapService(cfg)
	return mapService.ReverseGeocode(context.Background(), lat, lon)
}

// reverseGeocodeBaidu 使用百度地图API进行逆地理编码
func reverseGeocodeBaidu(ak string, lat, lon float64) (*GeocodeResult, error) {
	if ak == "" {
		return nil, fmt.Errorf("百度地图 API Key 未配置")
	}

	// 百度地图使用BD09坐标系，如果传入的是WGS84，需要转换
	// 这里假设传入的是WGS84坐标，需要转换为BD09
	// 简化处理：直接使用传入的坐标（实际应用中可能需要坐标转换）
	bdLat, bdLon := lat, lon

	apiURL := fmt.Sprintf("https://api.map.baidu.com/reverse_geocoding/v3/?ak=%s&output=json&coordtype=wgs84ll&location=%f,%f",
		ak, bdLat, bdLon)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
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
				Province      string `json:"province"`
				City          string `json:"city"`
				District      string `json:"district"`
				Street        string `json:"street"`
				StreetNumber  string `json:"street_number"`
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
		Street:        result.Result.AddressComponent.Street,
		StreetNumber:  result.Result.AddressComponent.StreetNumber,
		Formatted:    result.Result.FormattedAddress,
	}, nil
}

// reverseGeocodeAmap 使用高德地图API进行逆地理编码
func reverseGeocodeAmap(key string, lat, lon float64) (*GeocodeResult, error) {
	if key == "" {
		return nil, fmt.Errorf("高德地图 API Key 未配置")
	}

	apiURL := "https://restapi.amap.com/v3/geocode/regeo"
	params := url.Values{}
	params.Set("key", key)
	params.Set("location", fmt.Sprintf("%f,%f", lon, lat)) // 高德使用 经度,纬度
	params.Set("output", "json")
	params.Set("radius", "1000")
	params.Set("extensions", "all")

	fullURL := apiURL + "?" + params.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(fullURL)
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
				Neighborhood struct {
					Name string `json:"name"`
				} `json:"neighborhood"`
				Building struct {
					Name string `json:"name"`
				} `json:"building"`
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
		Street:        street,
		StreetNumber:  streetNumber,
		Formatted:    addr.FormattedAddress,
	}, nil
}

