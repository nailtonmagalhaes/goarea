// Package area fornece funções para calcular áreas de formas geométricas.
package goarea

import "math"

// Pi é uma proporção numérica definida pela relação entre
// o perímetro de uma circunferência e seu diâmetro
const Pi = 3.1416

// Circle calcula a área de uma circunferência dado o raio.
// A fórmula utilizada é: π × raio²
func Circle(raio float64) float64 {
	return math.Pow(raio, 2) * Pi
}

// Rectangle calcula a área de um retângulo dados a base e altura.
// A fórmula utilizada é: base × altura
func Rectangle(base, altura float64) float64 {
	return base * altura
}

// Triangle calcula a área de um triângulo dados a base e altura.
// A fórmula utilizada é: (base × altura) / 2
func Triangle(base, altura float64) float64 {
	return (base * altura) / 2
}

// Square calcula a área de um quadrado dado o lado.
// A fórmula utilizada é: lado²
func Square(lado float64) float64 {
	return math.Pow(lado, 2)
}
