---
name: weather
description: Get current weather and forecasts with verified location matching (no API key required).
---

# Weather

Prefer `wttr.in` for quick current conditions or non-Latin city names; use Open-Meteo for structured multi-day forecasts after verifying coordinates. Always restate matched location, region/country, and observation time.

## wttr.in (Quick & Direct)
- Current: `curl -s "https://wttr.in/Sao+Paulo?format=%l:+%c+%t+%h+%w&m"`
- Detailed JSON: `curl -s "https://wttr.in/Sao+Paulo?format=j1"`
- URL-encode spaces (`+`) and non-ASCII text; append `&m` for metric units.

## Open-Meteo (Structured Forecast)
1. Geocode & verify `country`, `admin1`, and `population`:
   `curl -s "https://geocoding-api.open-meteo.com/v1/search?name=Sao+Paulo&count=3&format=json"`
2. Fetch forecast using verified `latitude`/`longitude` and `timezone=auto`:
   `curl -s "https://api.open-meteo.com/v1/forecast?latitude=-23.55&longitude=-46.63&current=temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m&daily=weather_code,temperature_2m_max,temperature_2m_min&forecast_days=3&timezone=auto"`