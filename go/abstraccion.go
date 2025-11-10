package main

import "fmt"

// Ejemplo 1
type Figura interface { Area() float64 }

// Ejemplo 2
type Animal interface { Sonido() string }

// Ejemplo 3
type Vehiculo interface { Mover() }

// Ejemplo 4
type Empleado interface { CalcularSalario() float64 }

// Ejemplo 5
type Dispositivo interface { Encender() }
