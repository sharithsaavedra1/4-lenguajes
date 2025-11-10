package main

// Ejemplo 1
type Persona struct {
    nombre string
}
func (p *Persona) GetNombre() string { return p.nombre }
func (p *Persona) SetNombre(n string) { p.nombre = n }

// Ejemplo 2
type Producto struct {
    precio float64
}
func (p *Producto) GetPrecio() float64 { return p.precio }
func (p *Producto) SetPrecio(v float64) { p.precio = v }

// Ejemplo 3
type Estudiante struct {
    edad int
}
func (e *Estudiante) GetEdad() int { return e.edad }
func (e *Estudiante) SetEdad(v int) { e.edad = v }

// Ejemplo 4
type Libro struct {
    titulo string
}
func (l *Libro) GetTitulo() string { return l.titulo }
func (l *Libro) SetTitulo(t string) { l.titulo = t }

// Ejemplo 5
type Computadora struct {
    ram int
}
func (c *Computadora) GetRam() int { return c.ram }
func (c *Computadora) SetRam(v int) { c.ram = v }
