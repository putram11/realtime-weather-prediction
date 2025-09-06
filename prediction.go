package main

import (
	"math"
	"math/rand"
	"strings"
	"time"
)

// generateRealisticTemperature generates realistic temperature based on Indonesian climate
func (we *WeatherEngine) generateRealisticTemperature(cityName, province string) float64 {
	now := time.Now()
	hour := now.Hour()
	
	// Base temperature by region
	var baseTemp float64
	switch {
	case strings.Contains(strings.ToLower(province), "jakarta") || strings.Contains(strings.ToLower(province), "jawa"):
		baseTemp = 28.0 // Jawa region
	case strings.Contains(strings.ToLower(province), "sumatera"):
		baseTemp = 29.0 // Sumatera region
	case strings.Contains(strings.ToLower(province), "kalimantan"):
		baseTemp = 30.0 // Kalimantan region
	case strings.Contains(strings.ToLower(province), "sulawesi"):
		baseTemp = 28.5 // Sulawesi region
	case strings.Contains(strings.ToLower(province), "bali"):
		baseTemp = 27.0 // Bali region
	case strings.Contains(strings.ToLower(province), "papua"):
		baseTemp = 26.0 // Papua region
	default:
		baseTemp = 28.0
	}
	
	// Daily temperature variation (cooler at night, hotter in afternoon)
	var tempVariation float64
	switch {
	case hour >= 0 && hour < 6: // Night/Early morning
		tempVariation = -4.0 + rand.Float64()*2.0
	case hour >= 6 && hour < 12: // Morning
		tempVariation = -1.0 + rand.Float64()*3.0
	case hour >= 12 && hour < 18: // Afternoon (hottest)
		tempVariation = 2.0 + rand.Float64()*4.0
	default: // Evening
		tempVariation = 0.0 + rand.Float64()*2.0
	}
	
	// Random variation
	randomVariation := (rand.Float64() - 0.5) * 3.0
	
	return math.Round((baseTemp+tempVariation+randomVariation)*10) / 10
}

// generateRealisticHumidity generates realistic humidity for Indonesian climate
func (we *WeatherEngine) generateRealisticHumidity(cityName, province string) float64 {
	now := time.Now()
	hour := now.Hour()
	
	// Base humidity (Indonesia is generally humid)
	baseHumidity := 75.0
	
	// Coastal cities tend to be more humid
	if strings.Contains(strings.ToLower(cityName), "jakarta") ||
		strings.Contains(strings.ToLower(cityName), "surabaya") ||
		strings.Contains(strings.ToLower(cityName), "medan") ||
		strings.Contains(strings.ToLower(cityName), "makassar") ||
		strings.Contains(strings.ToLower(cityName), "batam") {
		baseHumidity = 80.0
	}
	
	// Mountain cities are less humid
	if strings.Contains(strings.ToLower(cityName), "bandung") ||
		strings.Contains(strings.ToLower(cityName), "bogor") {
		baseHumidity = 70.0
	}
	
	// Daily humidity variation (higher at night, lower in afternoon)
	var humidityVariation float64
	switch {
	case hour >= 0 && hour < 6: // Night/Early morning (highest humidity)
		humidityVariation = 5.0 + rand.Float64()*10.0
	case hour >= 6 && hour < 12: // Morning
		humidityVariation = 0.0 + rand.Float64()*5.0
	case hour >= 12 && hour < 18: // Afternoon (lowest humidity)
		humidityVariation = -10.0 + rand.Float64()*5.0
	default: // Evening
		humidityVariation = 0.0 + rand.Float64()*8.0
	}
	
	humidity := baseHumidity + humidityVariation + (rand.Float64()-0.5)*5.0
	
	// Clamp between 40-95%
	if humidity < 40 {
		humidity = 40
	}
	if humidity > 95 {
		humidity = 95
	}
	
	return math.Round(humidity*10) / 10
}

// generateRealisticWindSpeed generates realistic wind speed
func (we *WeatherEngine) generateRealisticWindSpeed() float64 {
	// Indonesia generally has light to moderate winds
	baseWind := 5.0 + rand.Float64()*10.0 // 5-15 km/h base
	
	// Add some variation
	variation := (rand.Float64() - 0.5) * 8.0
	windSpeed := baseWind + variation
	
	if windSpeed < 0 {
		windSpeed = 0
	}
	if windSpeed > 30 {
		windSpeed = 30
	}
	
	return math.Round(windSpeed*10) / 10
}

// generateRealisticPressure generates realistic atmospheric pressure
func (we *WeatherEngine) generateRealisticPressure() float64 {
	// Standard atmospheric pressure at sea level is 1013.25 hPa
	// In tropics, it varies typically between 1008-1018 hPa
	basePressure := 1010.0 + rand.Float64()*8.0 // 1010-1018 hPa
	
	// Small random variation
	variation := (rand.Float64() - 0.5) * 4.0
	pressure := basePressure + variation
	
	return math.Round(pressure*10) / 10
}

// generateWeatherDescription generates weather description based on conditions
func (we *WeatherEngine) generateWeatherDescription(temp, humidity, windSpeed float64) string {
	descriptions := []string{}
	
	// Temperature based description
	if temp < 22 {
		descriptions = append(descriptions, "Sejuk")
	} else if temp < 28 {
		descriptions = append(descriptions, "Nyaman")
	} else if temp < 33 {
		descriptions = append(descriptions, "Hangat")
	} else {
		descriptions = append(descriptions, "Panas")
	}
	
	// Humidity and wind based weather condition
	if humidity > 85 && windSpeed < 5 {
		descriptions = append(descriptions, "Lembab, Berpotensi Hujan")
	} else if humidity > 80 {
		descriptions = append(descriptions, "Lembab")
	} else if humidity > 75 && windSpeed > 15 {
		descriptions = append(descriptions, "Berangin")
	} else if humidity < 60 {
		descriptions = append(descriptions, "Kering")
	} else if windSpeed > 20 {
		descriptions = append(descriptions, "Berangin Kencang")
	} else {
		conditions := []string{"Cerah", "Berawan", "Cerah Berawan", "Kabut Tipis"}
		descriptions = append(descriptions, conditions[rand.Intn(len(conditions))])
	}
	
	return strings.Join(descriptions, ", ")
}

// generatePrediction creates weather prediction based on current conditions
func (we *WeatherEngine) generatePrediction(weather WeatherData) WeatherPrediction {
	// Calculate rain probability based on humidity, temperature, and wind
	rainProb := we.calculateRainProbability(weather.Humidity, weather.Temperature, weather.WindSpeed, weather.Pressure)
	
	// Generate temperature trend
	tempTrend := we.calculateTemperatureTrend(weather.Temperature)
	
	// Generate short-term forecast
	shortTerm := we.generateShortTermForecast(weather)
	
	// Determine alert level
	alertLevel := we.determineAlertLevel(weather, rainProb)
	
	prediction := WeatherPrediction{
		CurrentWeather: weather,
		ShortTerm:      shortTerm,
		RainChance:     rainProb,
		AlertLevel:     alertLevel,
	}
	
	// Update weather data with prediction info
	weather.TempTrend = tempTrend
	weather.RainProbability = rainProb
	weather.Prediction = shortTerm
	prediction.CurrentWeather = weather
	
	return prediction
}

// calculateRainProbability calculates probability of rain based on weather conditions
func (we *WeatherEngine) calculateRainProbability(humidity, temperature, windSpeed, pressure float64) float64 {
	rainProb := 0.0
	
	// High humidity increases rain probability
	if humidity > 85 {
		rainProb += 40.0
	} else if humidity > 80 {
		rainProb += 25.0
	} else if humidity > 75 {
		rainProb += 15.0
	} else if humidity > 70 {
		rainProb += 5.0
	}
	
	// Low pressure increases rain probability
	if pressure < 1008 {
		rainProb += 30.0
	} else if pressure < 1010 {
		rainProb += 15.0
	} else if pressure < 1012 {
		rainProb += 5.0
	}
	
	// Temperature considerations
	if temperature > 30 && humidity > 80 {
		rainProb += 20.0 // Hot and humid = afternoon thunderstorms
	}
	
	// Wind considerations
	if windSpeed < 3 && humidity > 85 {
		rainProb += 15.0 // Calm and humid = potential rain
	} else if windSpeed > 20 {
		rainProb += 10.0 // Strong wind can bring rain clouds
	}
	
	// Time of day consideration
	hour := time.Now().Hour()
	if hour >= 13 && hour <= 17 && temperature > 30 { // Afternoon thunderstorm time
		rainProb += 15.0
	} else if hour >= 18 && hour <= 22 { // Evening rain common in tropics
		rainProb += 10.0
	}
	
	// Add some randomness
	rainProb += (rand.Float64() - 0.5) * 20.0
	
	// Clamp between 0-100
	if rainProb < 0 {
		rainProb = 0
	}
	if rainProb > 100 {
		rainProb = 100
	}
	
	return math.Round(rainProb*10) / 10
}

// calculateTemperatureTrend determines if temperature is rising, falling, or stable
func (we *WeatherEngine) calculateTemperatureTrend(currentTemp float64) string {
	hour := time.Now().Hour()
	
	switch {
	case hour >= 6 && hour < 14: // Morning to early afternoon - rising
		return "Naik"
	case hour >= 14 && hour < 18: // Late afternoon - stable/peak
		return "Stabil"
	case hour >= 18 && hour < 22: // Evening - falling
		return "Turun"
	default: // Night to early morning - stable/cool
		return "Stabil"
	}
}

// generateShortTermForecast generates a short-term forecast description
func (we *WeatherEngine) generateShortTermForecast(weather WeatherData) string {
	hour := time.Now().Hour()
	rainProb := we.calculateRainProbability(weather.Humidity, weather.Temperature, weather.WindSpeed, weather.Pressure)
	
	var forecast string
	
	// Base forecast on time of day and conditions
	if hour >= 6 && hour < 12 { // Morning
		if rainProb > 70 {
			forecast = "Pagi ini berpotensi hujan"
		} else if rainProb > 40 {
			forecast = "Pagi cerah berawan, siang mungkin hujan"
		} else {
			forecast = "Pagi cerah, siang hangat"
		}
	} else if hour >= 12 && hour < 18 { // Afternoon
		if rainProb > 70 {
			forecast = "Sore ini kemungkinan besar hujan"
		} else if rainProb > 40 {
			forecast = "Sore berawan, malam mungkin hujan"
		} else {
			forecast = "Sore cerah, malam sejuk"
		}
	} else if hour >= 18 && hour < 22 { // Evening
		if rainProb > 70 {
			forecast = "Malam ini berpotensi hujan"
		} else if rainProb > 40 {
			forecast = "Malam berawan, besok pagi cerah"
		} else {
			forecast = "Malam cerah, besok pagi sejuk"
		}
	} else { // Night/Early morning
		if rainProb > 70 {
			forecast = "Dini hari kemungkinan hujan"
		} else if rainProb > 40 {
			forecast = "Dini hari berawan, pagi cerah"
		} else {
			forecast = "Malam tenang, pagi cerah"
		}
	}
	
	// Add temperature consideration
	if weather.Temperature > 32 {
		forecast += " (Cuaca panas)"
	} else if weather.Temperature < 24 {
		forecast += " (Cuaca sejuk)"
	}
	
	return forecast
}

// determineAlertLevel determines the weather alert level
func (we *WeatherEngine) determineAlertLevel(weather WeatherData, rainProb float64) string {
	// Check for extreme conditions
	if weather.Temperature > 36 {
		return "PANAS EKSTREM"
	}
	
	if weather.WindSpeed > 25 {
		return "ANGIN KENCANG"
	}
	
	if rainProb > 80 && weather.WindSpeed > 15 {
		return "POTENSI BADAI"
	}
	
	if rainProb > 70 {
		return "HUJAN LEBAT"
	}
	
	if weather.Humidity > 90 && weather.Temperature > 30 {
		return "GERAH TINGGI"
	}
	
	if rainProb > 50 {
		return "HUJAN RINGAN"
	}
	
	if weather.Temperature > 33 {
		return "CUACA PANAS"
	}
	
	return "NORMAL"
}
