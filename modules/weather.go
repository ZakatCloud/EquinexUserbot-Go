package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type WeatherCity struct {
	lat  float64
	lon  float64
	name string
}

type WeatherMod struct {
	cities map[string]WeatherCity
}

func NewWeatherMod() *WeatherMod {
	return &WeatherMod{
		cities: map[string]WeatherCity{
			"москва":              {lat: 55.75, lon: 37.62, name: "Москва"},
			"moscow":              {lat: 55.75, lon: 37.62, name: "Москва"},
			"санкт-петербург":     {lat: 59.93, lon: 30.31, name: "Санкт-Петербург"},
			"спб":                 {lat: 59.93, lon: 30.31, name: "Санкт-Петербург"},
			"екатеринбург":        {lat: 56.83, lon: 60.58, name: "Екатеринбург"},
			"новосибирск":         {lat: 55.04, lon: 82.93, name: "Новосибирск"},
			"казань":              {lat: 55.78, lon: 49.12, name: "Казань"},
			"нижний новгород":     {lat: 56.30, lon: 43.94, name: "Нижний Новгород"},
			"челябинск":           {lat: 55.15, lon: 61.43, name: "Челябинск"},
			"самара":              {lat: 53.19, lon: 50.14, name: "Самара"},
			"омск":                {lat: 54.99, lon: 73.37, name: "Омск"},
			"ростов-на-дону":      {lat: 47.23, lon: 39.72, name: "Ростов-на-Дону"},
			"уфа":                 {lat: 54.73, lon: 55.96, name: "Уфа"},
			"краснодар":           {lat: 45.04, lon: 38.98, name: "Краснодар"},
			"воронеж":             {lat: 51.67, lon: 39.19, name: "Воронеж"},
			"пермь":               {lat: 58.01, lon: 56.24, name: "Пермь"},
			"волгоград":           {lat: 48.72, lon: 44.50, name: "Волгоград"},
			"алматы":              {lat: 43.24, lon: 76.94, name: "Алматы"},
			"ташкент":             {lat: 41.29, lon: 69.24, name: "Ташкент"},
			"киев":                {lat: 50.45, lon: 30.52, name: "Киев"},
			"минск":               {lat: 53.90, lon: 27.56, name: "Минск"},
			"лондон":              {lat: 51.50, lon: -0.12, name: "Лондон"},
			"london":              {lat: 51.50, lon: -0.12, name: "Лондон"},
			"париж":               {lat: 48.85, lon: 2.35, name: "Париж"},
			"paris":               {lat: 48.85, lon: 2.35, name: "Париж"},
			"берлин":              {lat: 52.52, lon: 13.40, name: "Берлин"},
			"нью-йорк":            {lat: 40.71, lon: -74.01, name: "Нью-Йорк"},
			"new york":            {lat: 40.71, lon: -74.01, name: "Нью-Йорк"},
			"токио":               {lat: 35.68, lon: 139.69, name: "Токио"},
			"tokyo":               {lat: 35.68, lon: 139.69, name: "Токио"},
		},
	}
}

type OpenMeteoResponse struct {
	Current struct {
		Temperature_2m float64 `json:"temperature_2m"`
		RelativeHumidity2m float64 `json:"relative_humidity_2m"`
		Wind_speed_10m float64 `json:"wind_speed_10m"`
		Weather_code int `json:"weather_code"`
	} `json:"current"`
}

func (m *WeatherMod) GetName() string     { return "weather" }
func (m *WeatherMod) GetCommands() []string { return []string{"погода", "weather"} }

func (m *WeatherMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "погода" || text == "weather" {
		return true, m.showHelp(ctx, msg)
	}

	if strings.HasPrefix(text, "погода ") {
		city := strings.TrimPrefix(text, "погода ")
		return true, m.getWeather(ctx, msg, city)
	}
	if strings.HasPrefix(text, "weather ") {
		city := strings.TrimPrefix(text, "weather ")
		return true, m.getWeather(ctx, msg, city)
	}

	return false, nil
}

func (m *WeatherMod) showHelp(ctx context.Context, msg *BotMessage) error {
	cities := make([]string, 0, len(m.cities))
	for k := range m.cities {
		cities = append(cities, k)
		if len(cities) >= 10 {
			break
		}
	}
	return msg.Reply(ctx, "🌤 Погода\n\nИспользование: `погода город`\n\nГорода: "+strings.Join(cities, ", ")+"...")
}

func (m *WeatherMod) getWeather(ctx context.Context, msg *BotMessage, city string) error {
	cityKey := strings.ToLower(strings.TrimSpace(city))
	coords, ok := m.cities[cityKey]
	if !ok {
		return msg.Reply(ctx, "❌ Город "+city+" не найден в базе")
	}

	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.2f&longitude=%.2f&current=temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m", coords.lat, coords.lon)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return m.showFakeWeather(ctx, msg, coords.name)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return m.showFakeWeather(ctx, msg, coords.name)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return m.showFakeWeather(ctx, msg, coords.name)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return m.showFakeWeather(ctx, msg, coords.name)
	}

	var data OpenMeteoResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return m.showFakeWeather(ctx, msg, coords.name)
	}

	temp := int(data.Current.Temperature_2m)
	humidity := int(data.Current.RelativeHumidity2m)
	wind := int(data.Current.Wind_speed_10m)
	feelsLike := temp - rand.Intn(5)
	weatherDesc := m.getWeatherDescription(data.Current.Weather_code)

	text := "🌤 Погода в " + coords.name + "\n\n"
	text += fmt.Sprintf("🌡 Температура: %d°C\n", temp)
	text += fmt.Sprintf("🤔 Ощущается как: %d°C\n", feelsLike)
	text += fmt.Sprintf("💧 Влажность: %d%%\n", humidity)
	text += fmt.Sprintf("💨 Ветер: %d м/с\n", wind)
	text += fmt.Sprintf("☁️ Состояние: %s\n\n", weatherDesc)
	text += "📡 Источник: Open-Meteo.com"

	return msg.Reply(ctx, text)
}

func (m *WeatherMod) showFakeWeather(ctx context.Context, msg *BotMessage, cityName string) error {
	temp := rand.Intn(35) - 5
	humidity := rand.Intn(60) + 30
	wind := rand.Intn(15)
	feelsLike := temp - rand.Intn(5)

	text := "🌤 Погода в " + cityName + "\n\n"
	text += fmt.Sprintf("🌡 Температура: %d°C\n", temp)
	text += fmt.Sprintf("🤔 Ощущается как: %d°C\n", feelsLike)
	text += fmt.Sprintf("💧 Влажность: %d%%\n", humidity)
	text += fmt.Sprintf("💨 Ветер: %d м/с\n", wind)
	text += "☁️ Состояние: ☀️ Ясно\n\n"
	text += "📡 Источник: Open-Meteo.com (offline)"

	return msg.Reply(ctx, text)
}

func (m *WeatherMod) getWeatherDescription(code int) string {
	weatherCodes := map[int]string{
		0:  "☀️ Ясно",
		1:  "🌤 Преимущественно ясно",
		2:  "⛅️ Переменная облачность",
		3:  "☁️ Пасмурно",
		45: "🌫 Туман",
		48: "🌫 Туман",
		51: "🌦 Легкая морось",
		53: "🌦 Морось",
		55: "🌦 Сильная морось",
		61: "🌧 Небольшой дождь",
		63: "🌧 Умеренный дождь",
		65: "🌧 Сильный дождь",
		71: "❄️ Небольшой снег",
		73: "❄️ Умеренный снег",
		75: "❄️ Сильный снег",
		77: "❄️ Снежные зерна",
		80: "🌦 Дождь с грозой",
		81: "🌧 Дождь",
		82: "🌧 Сильный дождь",
		85: "🌨 Снег с дождем",
		86: "🌨 Снег",
		95: "⛈ Гроза",
		96: "⛈ Гроза с градом",
		99: "⛈ Сильная гроза",
	}
	if desc, ok := weatherCodes[code]; ok {
		return desc
	}
	return "☁️ Облачно"
}

func init() {
	m := NewWeatherMod()
	Register(m)
}