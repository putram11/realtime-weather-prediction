# 🌤️ Indonesian Weather Prediction Engine

**Real-time weather monitoring dan prediction system untuk kota-kota besar di Indonesia** dengan Go concurrency, WebSocket streaming, dan dashboard interaktif.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![WebSocket](https://img.shields.io/badge/WebSocket-Real--time-FF6B6B?style=for-the-badge)
![Indonesian Cities](https://img.shields.io/badge/Cities-20+-red?style=for-the-badge)

## 🚀 Features

### ⚡ Real-time Performance
- **Concurrent data fetching** dengan Go goroutines dan worker pools
- **WebSocket streaming** untuk update real-time ke dashboard
- **Low-latency prediction engine** dengan caching yang efisien
- **Non-blocking architecture** untuk high-throughput

### 🇮🇩 Indonesian Focus
- **20+ kota besar Indonesia** (Jakarta, Surabaya, Medan, dll.)
- **Climate-aware predictions** berdasarkan pola cuaca tropis Indonesia
- **Bahasa Indonesia interface** dan weather descriptions
- **Regional temperature/humidity patterns** untuk akurasi tinggi

### 🔌 Multiple Weather Sources
- **OpenWeatherMap API** integration (production-ready)
- **BMKG API** support (Indonesian Meteorological Agency)
- **Mock provider** untuk development dan demo
- **Pluggable provider system** untuk mudah extend

### 📊 Advanced Prediction Engine
- **Rain probability calculation** berdasarkan multiple factors
- **Temperature trend analysis** (naik/turun/stabil)
- **Weather alert system** (normal → panas ekstrem)
- **Short-term forecasting** dengan contextual descriptions

### 🎨 Interactive Dashboard
- **Real-time weather cards** dengan auto-refresh
- **Responsive design** untuk desktop dan mobile
- **Color-coded alerts** dan visual indicators
- **Statistics overview** dan aggregate data
- **WebSocket status** dan connection monitoring

## 🛠️ Quick Start

### 1. Clone Repository
```bash
git clone https://github.com/putram11/realtime-weather-prediction.git
cd realtime-weather-prediction
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Run dengan Mock Data (Demo)
```bash
go run .
```

### 4. Akses Dashboard
```
Dashboard: http://localhost:8080
API: http://localhost:8080/api/weather
WebSocket: ws://localhost:8080/ws
```

## 🎯 Indonesian Cities Covered

| Region | Cities |
|--------|--------|
| **Jawa** | Jakarta, Surabaya, Bandung, Semarang, Yogyakarta, Bekasi, Tangerang, Depok, Bogor |
| **Sumatera** | Medan, Pekanbaru, Palembang, Banda Aceh, Batam |
| **Kalimantan** | Balikpapan, Banjarmasin |
| **Sulawesi** | Makassar, Manado |
| **Bali & Nusa Tenggara** | Denpasar |
| **Maluku** | Ambon |

## 📡 API Reference

### REST Endpoints

#### Get All Weather Data
```http
GET /api/weather
```

#### Get Specific City Weather
```http
GET /api/weather/{cityId}
```

#### Get All Predictions
```http
GET /api/predictions
```

### WebSocket Events
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = function(event) {
    const prediction = JSON.parse(event.data);
    console.log('Weather update:', prediction);
};
```

## 🔧 Configuration

Copy `.env.example` to `.env` and configure:

```bash
# Weather Provider (mock, openweathermap, bmkg)
WEATHER_PROVIDER=mock

# OpenWeatherMap API Key (optional)
OPENWEATHER_API_KEY=your_api_key_here

# Server Settings
SERVER_PORT=8080
WEATHER_UPDATE_INTERVAL=2m
```

## 🤝 Contributing

Contributions welcome! Please check out our contributing guidelines.

## 📄 License

This project is licensed under the MIT License.

---

**Made with ❤️ for Indonesia** 🇮🇩