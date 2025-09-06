package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

// WeatherData represents real-time weather information for a city
type WeatherData struct {
	CityID      string    `json:"city_id"`
	CityName    string    `json:"city_name"`
	Province    string    `json:"province"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	WindSpeed   float64   `json:"wind_speed"`
	Pressure    float64   `json:"pressure"`
	Description string    `json:"description"`
	Timestamp   time.Time `json:"timestamp"`

	// Prediction fields
	TempTrend       string  `json:"temp_trend"`
	RainProbability float64 `json:"rain_probability"`
	Prediction      string  `json:"prediction"`
}

// WeatherPrediction contains processed weather prediction
type WeatherPrediction struct {
	CurrentWeather WeatherData `json:"current_weather"`
	ShortTerm      string      `json:"short_term_forecast"`
	RainChance     float64     `json:"rain_chance"`
	AlertLevel     string      `json:"alert_level"`
}

// Indonesian cities configuration
var IndonesianCities = []struct {
	ID       string
	Name     string
	Province string
	Lat      float64
	Lon      float64
}{
	{"JKT", "Jakarta", "DKI Jakarta", -6.2088, 106.8456},
	{"SBY", "Surabaya", "Jawa Timur", -7.2575, 112.7521},
	{"MDN", "Medan", "Sumatera Utara", 3.5952, 98.6722},
	{"BDG", "Bandung", "Jawa Barat", -6.9175, 107.6191},
	{"SMG", "Semarang", "Jawa Tengah", -6.9667, 110.4167},
	{"YGY", "Yogyakarta", "DI Yogyakarta", -7.7956, 110.3695},
	{"DPS", "Denpasar", "Bali", -8.6500, 115.2167},
	{"PKU", "Pekanbaru", "Riau", 0.5333, 101.4500},
	{"PLG", "Palembang", "Sumatera Selatan", -2.9167, 104.7458},
	{"BNA", "Banda Aceh", "Aceh", 5.5483, 95.3239},
	{"BTM", "Batam", "Kepulauan Riau", 1.1300, 104.0533},
	{"BKS", "Bekasi", "Jawa Barat", -6.2383, 106.9756},
	{"TNG", "Tangerang", "Banten", -6.1783, 106.6319},
	{"DPK", "Depok", "Jawa Barat", -6.4000, 106.8189},
	{"BGR", "Bogor", "Jawa Barat", -6.5950, 106.8161},
	{"MKS", "Makassar", "Sulawesi Selatan", -5.1477, 119.4327},
	{"MND", "Manado", "Sulawesi Utara", 1.4748, 124.8421},
	{"BPN", "Balikpapan", "Kalimantan Timur", -1.2379, 116.8529},
	{"BJM", "Banjarmasin", "Kalimantan Selatan", -3.3194, 114.5906},
	{"AMQ", "Ambon", "Maluku", -3.6954, 128.1814},
}

// WeatherEngine manages the real-time weather prediction system
type WeatherEngine struct {
	cities         []WeatherData
	predictions    map[string]WeatherPrediction
	clients        map[*websocket.Conn]bool
	broadcast      chan WeatherPrediction
	register       chan *websocket.Conn
	unregister     chan *websocket.Conn
	mu             sync.RWMutex
	logger         *logrus.Logger
	updateTicker   *time.Ticker
	ctx            context.Context
	cancel         context.CancelFunc
	provider       WeatherProvider
	config         *Config
	updateInterval time.Duration
}

// NewWeatherEngine creates a new weather prediction engine
func NewWeatherEngine(provider WeatherProvider) *WeatherEngine {
	ctx, cancel := context.WithCancel(context.Background())

	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	return &WeatherEngine{
		cities:         make([]WeatherData, 0),
		predictions:    make(map[string]WeatherPrediction),
		clients:        make(map[*websocket.Conn]bool),
		broadcast:      make(chan WeatherPrediction),
		register:       make(chan *websocket.Conn),
		unregister:     make(chan *websocket.Conn),
		logger:         logger,
		ctx:            ctx,
		cancel:         cancel,
		provider:       provider,
		config:         LoadConfig(),
		updateInterval: 2 * time.Minute,
	}
}

// SetUpdateInterval sets the weather update interval
func (we *WeatherEngine) SetUpdateInterval(interval time.Duration) {
	we.updateInterval = interval
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	// Load configuration
	config := LoadConfig()

	// Initialize weather provider based on configuration
	var provider WeatherProvider
	switch config.WeatherProvider {
	case "openweathermap":
		if config.OpenWeatherAPIKey != "" {
			provider = NewOpenWeatherMapProvider(config.OpenWeatherAPIKey)
		} else {
			provider = NewMockWeatherProvider()
		}
	case "bmkg":
		provider = NewBMKGProvider()
	default:
		provider = NewMockWeatherProvider()
	}

	engine := NewWeatherEngine(provider)

	// Update the ticker interval based on config
	engine.SetUpdateInterval(config.WeatherUpdateInterval)

	// Start the weather engine
	go engine.Run()

	// Setup HTTP routes
	r := mux.NewRouter()

	// API endpoints
	r.HandleFunc("/api/weather", engine.GetAllWeather).Methods("GET")
	r.HandleFunc("/api/weather/{cityId}", engine.GetCityWeather).Methods("GET")
	r.HandleFunc("/api/predictions", engine.GetAllPredictions).Methods("GET")
	r.HandleFunc("/api/predictions/{cityId}", engine.GetCityPrediction).Methods("GET")
	r.HandleFunc("/api/config", engine.GetConfig).Methods("GET")

	// WebSocket endpoint for real-time updates
	r.HandleFunc("/ws", engine.HandleWebSocket)

	// Static dashboard (simple HTML interface)
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	serverAddr := ":" + config.ServerPort

	engine.logger.Info("🚀 Weather Prediction Engine started on " + serverAddr)
	engine.logger.Info("📊 Dashboard: http://localhost:" + config.ServerPort)
	engine.logger.Info("🔌 WebSocket: ws://localhost:" + config.ServerPort + "/ws")
	engine.logger.Info("🌤️  API: http://localhost:" + config.ServerPort + "/api/weather")
	engine.logger.Infof("🌍 Weather Provider: %s", provider.GetProviderName())
	engine.logger.Infof("⏱️  Update Interval: %v", config.WeatherUpdateInterval)

	log.Fatal(http.ListenAndServe(serverAddr, r))
}

// Run starts the main weather engine loop
func (we *WeatherEngine) Run() {
	// Start periodic weather updates using the configured interval
	we.updateTicker = time.NewTicker(we.updateInterval)
	defer we.updateTicker.Stop()

	// Initial weather fetch
	go we.FetchAllWeatherData()

	for {
		select {
		case <-we.ctx.Done():
			return

		case <-we.updateTicker.C:
			we.logger.Info("🔄 Updating weather data for all cities...")
			go we.FetchAllWeatherData()

		case client := <-we.register:
			we.clients[client] = true
			we.logger.Info("📱 New WebSocket client connected")

		case client := <-we.unregister:
			if _, ok := we.clients[client]; ok {
				delete(we.clients, client)
				client.Close()
				we.logger.Info("📱 WebSocket client disconnected")
			}

		case prediction := <-we.broadcast:
			for client := range we.clients {
				err := client.WriteJSON(prediction)
				if err != nil {
					we.logger.Error("Error sending to WebSocket client:", err)
					client.Close()
					delete(we.clients, client)
				}
			}
		}
	}
}

// FetchAllWeatherData fetches weather data for all Indonesian cities concurrently
func (we *WeatherEngine) FetchAllWeatherData() {
	var wg sync.WaitGroup
	weatherChan := make(chan WeatherData, len(IndonesianCities))

	// Worker pool for concurrent API calls
	semaphore := make(chan struct{}, 10) // Limit to 10 concurrent requests

	for _, city := range IndonesianCities {
		wg.Add(1)
		go func(cityInfo struct {
			ID       string
			Name     string
			Province string
			Lat      float64
			Lon      float64
		}) {
			defer wg.Done()

			semaphore <- struct{}{}        // Acquire semaphore
			defer func() { <-semaphore }() // Release semaphore

			weather := we.fetchCityWeather(cityInfo.ID, cityInfo.Name, cityInfo.Province, cityInfo.Lat, cityInfo.Lon)
			weatherChan <- weather

		}(city)
	}

	go func() {
		wg.Wait()
		close(weatherChan)
	}()

	// Collect results and process predictions
	var newWeatherData []WeatherData
	for weather := range weatherChan {
		newWeatherData = append(newWeatherData, weather)

		// Generate prediction for this city
		prediction := we.generatePrediction(weather)

		we.mu.Lock()
		we.predictions[weather.CityID] = prediction
		we.mu.Unlock()

		// Broadcast update to WebSocket clients
		select {
		case we.broadcast <- prediction:
		default:
		}
	}

	we.mu.Lock()
	we.cities = newWeatherData
	we.mu.Unlock()

	we.logger.Infof("✅ Updated weather data for %d cities", len(newWeatherData))
}

// fetchCityWeather fetches weather data for a city using the configured provider
func (we *WeatherEngine) fetchCityWeather(cityID, cityName, province string, lat, lon float64) WeatherData {
	weather, err := we.provider.FetchWeather(lat, lon, cityName)
	if err != nil {
		we.logger.WithError(err).Errorf("Failed to fetch weather for %s", cityName)
		// Return mock data as fallback
		mockProvider := NewMockWeatherProvider()
		weather, _ = mockProvider.FetchWeather(lat, lon, cityName)
	}

	// Set additional fields
	weather.CityID = cityID
	weather.CityName = cityName
	weather.Province = province
	weather.Timestamp = time.Now()

	return weather
}

// HTTP Handlers
func (we *WeatherEngine) GetAllWeather(w http.ResponseWriter, r *http.Request) {
	we.mu.RLock()
	defer we.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   we.cities,
		"count":  len(we.cities),
	})
}

func (we *WeatherEngine) GetCityWeather(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cityID := vars["cityId"]

	we.mu.RLock()
	defer we.mu.RUnlock()

	for _, city := range we.cities {
		if city.CityID == cityID {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "success",
				"data":   city,
			})
			return
		}
	}

	http.Error(w, "City not found", http.StatusNotFound)
}

func (we *WeatherEngine) GetAllPredictions(w http.ResponseWriter, r *http.Request) {
	we.mu.RLock()
	defer we.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   we.predictions,
	})
}

func (we *WeatherEngine) GetCityPrediction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cityID := vars["cityId"]

	we.mu.RLock()
	prediction, exists := we.predictions[cityID]
	we.mu.RUnlock()

	if !exists {
		http.Error(w, "Prediction not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   prediction,
	})
}

func (we *WeatherEngine) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		we.logger.Error("WebSocket upgrade error:", err)
		return
	}

	we.register <- conn

	// Send current data to new client
	we.mu.RLock()
	for _, prediction := range we.predictions {
		conn.WriteJSON(prediction)
	}
	we.mu.RUnlock()

	// Handle client disconnection
	defer func() {
		we.unregister <- conn
	}()

	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// GetConfig returns engine configuration information
func (we *WeatherEngine) GetConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	configInfo := map[string]interface{}{
		"provider_name":      we.provider.GetProviderName(),
		"update_interval":    we.updateInterval.String(),
		"total_cities":       len(IndonesianCities),
		"active_connections": len(we.clients),
		"server_time":        time.Now().Format(time.RFC3339),
		"cities_monitored":   len(we.cities),
		"predictions_cached": len(we.predictions),
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   configInfo,
	})
}
