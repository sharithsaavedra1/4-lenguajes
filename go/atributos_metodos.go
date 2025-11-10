package main

import "fmt"

// Ejemplo 1
type Suma struct{}
func (s Suma) Sumar(a, b int) { fmt.Println(a + b) }

// Ejemplo 2
type Resta struct{}
func (r Resta) Restar(a, b int) int { return a - b }

// Ejemplo 3
type Persona struct{ Nombre string }
func (p Persona) Saludar() { fmt.Println("Hola", p.Nombre) }

// Ejemplo 4
type Cuadrado struct{ Lado int }
func (c Cuadrado) Area() int { return c.Lado * c.Lado }

// Ejemplo 5
type Perro struct{}
func (p Perro) Ladrar() { fmt.Println("Guau!") }
