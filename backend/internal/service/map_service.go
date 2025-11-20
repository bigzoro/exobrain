package service

import (
	"context"
	"exobrain/backend/internal/config"
)

// MapService 统一的地图服务接口
type MapService interface {
	// Geocode 地理编码：根据地址获取经纬度
	Geocode(ctx context.Context, address string) (*Location, error)
	
	// ReverseGeocode 逆地理编码：根据经纬度获取地址
	ReverseGeocode(ctx context.Context, lat, lon float64) (*GeocodeResult, error)
	
	// SearchPlace 地点搜索
	SearchPlace(ctx context.Context, keyword string, location *Location, radius int) ([]Place, error)
	
	// RoutePlanning 路线规划
	RoutePlanning(ctx context.Context, origin, destination *Location, mode RouteMode) (*Route, error)
	
	// NearbySearch 周边搜索
	NearbySearch(ctx context.Context, location *Location, keyword string, radius int) ([]Place, error)
	
	// GetProvider 获取服务商名称
	GetProvider() string
}

// Location 位置信息
type Location struct {
	Latitude  float64 `json:"latitude"`  // 纬度
	Longitude float64 `json:"longitude"` // 经度
	Address   string  `json:"address,omitempty"` // 地址（可选）
}

// Place 地点信息
type Place struct {
	ID          string   `json:"id"`           // 地点ID
	Name        string   `json:"name"`          // 名称
	Address     string   `json:"address"`      // 地址
	Location    Location `json:"location"`     // 位置
	Distance    float64  `json:"distance"`      // 距离（米）
	Type        string   `json:"type"`         // 类型
	Phone       string   `json:"phone,omitempty"` // 电话
	Rating      float64  `json:"rating,omitempty"` // 评分
}

// RouteMode 路线规划模式
type RouteMode string

const (
	RouteModeDriving RouteMode = "driving" // 驾车
	RouteModeWalking RouteMode = "walking"  // 步行
	RouteModeTransit RouteMode = "transit"  // 公交
	RouteModeRiding  RouteMode = "riding"   // 骑行
)

// Route 路线信息
type Route struct {
	Distance    float64   `json:"distance"`     // 距离（米）
	Duration    int       `json:"duration"`     // 时长（秒）
	Steps       []Step    `json:"steps"`        // 路线步骤
	Polyline    string    `json:"polyline"`     // 路线坐标串
	Mode        RouteMode `json:"mode"`         // 路线模式
}

// Step 路线步骤
type Step struct {
	Instruction string   `json:"instruction"` // 指示
	Distance    float64  `json:"distance"`    // 距离（米）
	Duration    int      `json:"duration"`    // 时长（秒）
	Location    Location `json:"location"`    // 位置
}

// NewMapService 创建地图服务实例（工厂方法）
func NewMapService(cfg *config.Config) MapService {
	provider := cfg.MapProvider
	if provider == "" {
		provider = "baidu"
	}
	
	switch provider {
	case "baidu":
		if cfg.BaiduMapAK != "" {
			return NewBaiduMapService(cfg.BaiduMapAK)
		}
	case "amap", "gaode":
		if cfg.AmapKey != "" {
			return NewAmapService(cfg.AmapKey)
		}
	case "tencent":
		if cfg.TencentMapKey != "" {
			return NewTencentMapService(cfg.TencentMapKey)
		}
	}
	
	// 默认返回百度地图服务
	if cfg.BaiduMapAK != "" {
		return NewBaiduMapService(cfg.BaiduMapAK)
	}
	
	// 如果没有配置，返回空实现
	return &NoopMapService{}
}

// NoopMapService 空实现（用于未配置地图服务时）
type NoopMapService struct{}

func (n *NoopMapService) Geocode(ctx context.Context, address string) (*Location, error) {
	return nil, ErrMapServiceNotConfigured
}

func (n *NoopMapService) ReverseGeocode(ctx context.Context, lat, lon float64) (*GeocodeResult, error) {
	return nil, ErrMapServiceNotConfigured
}

func (n *NoopMapService) SearchPlace(ctx context.Context, keyword string, location *Location, radius int) ([]Place, error) {
	return nil, ErrMapServiceNotConfigured
}

func (n *NoopMapService) RoutePlanning(ctx context.Context, origin, destination *Location, mode RouteMode) (*Route, error) {
	return nil, ErrMapServiceNotConfigured
}

func (n *NoopMapService) NearbySearch(ctx context.Context, location *Location, keyword string, radius int) ([]Place, error) {
	return nil, ErrMapServiceNotConfigured
}

func (n *NoopMapService) GetProvider() string {
	return "none"
}

var ErrMapServiceNotConfigured = &MapServiceError{Message: "地图服务未配置"}

// MapServiceError 地图服务错误
type MapServiceError struct {
	Message string
	Code    string
}

func (e *MapServiceError) Error() string {
	return e.Message
}

