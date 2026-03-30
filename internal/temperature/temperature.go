package temperature

import "math"

// FromCelsius converte Celsius em Fahrenheit e Kelvin conforme o desafio:
// F = C × 1.8 + 32; K = C + 273
func FromCelsius(c float64) (f, k float64) {
	f = c*1.8 + 32
	k = c + 273
	return f, k
}

// RoundDisplay arredonda para exibição: C e F com 1 casa; K com 2 casas.
func RoundDisplay(tempC, tempF, tempK float64) (float64, float64, float64) {
	return round1(tempC), round1(tempF), round2(tempK)
}

func round1(x float64) float64 {
	return math.Round(x*10) / 10
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}
