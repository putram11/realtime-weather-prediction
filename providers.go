package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OpenWeatherMapConfig holds configuration for OpenWeatherMap API
type OpenWeatherMapConfig struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

// OpenWeatherMapResponse represents the API response structure
type OpenWeatherMapResponse struct {
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity float64 `json:"humidity"`
		Pressure float64 `json:"pressure"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Name string `json:"name"`
}

// WeatherProvider interface for different weather APIs
type WeatherProvider interface {
	FetchWeather(lat, lon float64, cityName string) (WeatherData, error)
	GetProviderName() string
}

// OpenWeatherMapProvider implements WeatherProvider for OpenWeatherMap
type OpenWeatherMapProvider struct {
	config OpenWeatherMapConfig
	client *http.Client
}

// NewOpenWeatherMapProvider creates a new OpenWeatherMap provider
func NewOpenWeatherMapProvider(apiKey string) *OpenWeatherMapProvider {
	return &OpenWeatherMapProvider{
		config: OpenWeatherMapConfig{
			APIKey:  apiKey,
			BaseURL: "https://api.openweathermap.org/data/2.5/weather",
			Timeout: 10 * time.Second,
		},
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchWeather implements WeatherProvider interface
func (owm *OpenWeatherMapProvider) FetchWeather(lat, lon float64, cityName string) (WeatherData, error) {
	url := fmt.Sprintf("%s?lat=%f&lon=%f&appid=%s&units=metric&lang=id",
		owm.config.BaseURL, lat, lon, owm.config.APIKey)
	
	resp, err := owm.client.Get(url)
	if err != nil {
		return WeatherData{}, fmt.Errorf("failed to fetch weather: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return WeatherData{}, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return WeatherData{}, fmt.Errorf("failed to read response: %w", err)
	}
	
	var owmResp OpenWeatherMapResponse
	if err := json.Unmarshal(body, &owmResp); err != nil {
		return WeatherData{}, fmt.Errorf("failed to parse response: %w", err)
	}
	
	// Convert OpenWeatherMap response to our WeatherData format
	weather := WeatherData{
		CityName:    cityName,
		Temperature: owmResp.Main.Temp,
		Humidity:    owmResp.Main.Humidity,
		Pressure:    owmResp.Main.Pressure,
		WindSpeed:   owmResp.Wind.Speed * 3.6, // Convert m/s to km/h
		Timestamp:   time.Now(),
	}
	
	if len(owmResp.Weather) > 0 {
		weather.Description = owmResp.Weather[0].Description
	}
	
	return weather, nil
}

// GetProviderName returns the provider name
func (owm *OpenWeatherMapProvider) GetProviderName() string {
	return "OpenWeatherMap"
}

// MockWeatherProvider for testing/demo without API key
type MockWeatherProvider struct{}

// NewMockWeatherProvider creates a new mock provider
func NewMockWeatherProvider() *MockWeatherProvider {
	return &MockWeatherProvider{}
}

// FetchWeather implements WeatherProvider interface with mock data
func (mock *MockWeatherProvider) FetchWeather(lat, lon float64, cityName string) (WeatherData, error) {
	// Simulate API delay
	time.Sleep(100 * time.Millisecond)
	
	// Use the existing realistic data generation
	engine := &WeatherEngine{}
	
	// Find province for this city
	province := "Unknown"
	for _, city := range IndonesianCities {
		if city.Name == cityName {
			province = city.Province
			break
		}
	}
	
	baseTemp := engine.generateRealisticTemperature(cityName, province)
	humidity := engine.generateRealisticHumidity(cityName, province)
	windSpeed := engine.generateRealisticWindSpeed()
	pressure := engine.generateRealisticPressure()
	description := engine.generateWeatherDescription(baseTemp, humidity, windSpeed)
	
	return WeatherData{
		CityName:    cityName,
		Province:    province,
		Temperature: baseTemp,
		Humidity:    humidity,
		WindSpeed:   windSpeed,
		Pressure:    pressure,
		Description: description,
		Timestamp:   time.Now(),
	}, nil
}

// GetProviderName returns the provider name
func (mock *MockWeatherProvider) GetProviderName() string {
	return "Mock Provider (Demo Mode)"
}

// BMKGProvider for Indonesian Meteorological Agency (future implementation)
type BMKGProvider struct {
	client *http.Client
}

// NewBMKGProvider creates a new BMKG provider
func NewBMKGProvider() *BMKGProvider {
	return &BMKGProvider{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// FetchWeather implements WeatherProvider interface for BMKG
func (bmkg *BMKGProvider) FetchWeather(lat, lon float64, cityName string) (WeatherData, error) {
	// BMKG API implementation would go here
	// For now, fall back to mock data
	mock := NewMockWeatherProvider()
	return mock.FetchWeather(lat, lon, cityName)
}

// GetProviderName returns the provider name
func (bmkg *BMKGProvider) GetProviderName() string {
	return "BMKG (Indonesian Meteorological Agency)"
}
