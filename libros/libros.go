package libros

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Errores predefinidos que permiten identificar y manejar fácilmente los errores desde otras partes del programa.
var (
	ErrLibroNoEncontrado = errors.New("libro no encontrado en el catálogo")
	ErrLibroNoDisponible = errors.New("el libro no tiene copias disponibles")
	ErrDatosInvalidos    = errors.New("datos del libro invalidos")
)

// Libro representa la entidad del catalogo digital.
// Sus atributos están protegidos (encapsulados) para evitar cambios sin antes verificar que sean válidos.
type Libro struct {
	id         string
	titulo     string
	autor      string
	categoria  string
	disponible bool
}

// libroDTO permite convertir los datos del libro a formato JSON y recuperarlos desde ese formato.
type libroDTO struct {
	ID         string `json:"id"`
	Titulo     string `json:"titulo"`
	Autor      string `json:"autor"`
	Categoria  string `json:"categoria"`
	Disponible bool   `json:"disponible"`
}

// NuevoLibro valida las reglas de negocio antes de instanciar un Libro.
func NuevoLibro(id, titulo, autor, categoria string) (*Libro, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(titulo) == "" {
		return nil, fmt.Errorf("%w: el ID y el titulo son obligatorios", ErrDatosInvalidos)
	}
	return &Libro{
		id:         strings.TrimSpace(id),
		titulo:     strings.TrimSpace(titulo),
		autor:      strings.TrimSpace(autor),
		categoria:  strings.TrimSpace(categoria),
		disponible: true,
	}, nil
}

// Getters para acceder de forma segura a los atributos encapsulados.
func (l *Libro) ID() string        { return l.id }
func (l *Libro) Titulo() string    { return l.titulo }
func (l *Libro) Autor() string     { return l.autor }
func (l *Libro) Categoria() string { return l.categoria }
func (l *Libro) Disponible() bool  { return l.disponible }

// CambiarDisponibilidad controla la transición de estado del libro.
func (l *Libro) CambiarDisponibilidad(estado bool) {
	l.disponible = estado
}

// MarshalJSON implementa la interfaz json.Marshaler para exportar campos privados al JSON.
func (l Libro) MarshalJSON() ([]byte, error) {
	return json.Marshal(libroDTO{
		ID:         l.id,
		Titulo:     l.titulo,
		Autor:      l.autor,
		Categoria:  l.categoria,
		Disponible: l.disponible,
	})
}

// UnmarshalJSON implementa la interfaz json.Unmarshaler para reconstruir el objeto encapsulado.
func (l *Libro) UnmarshalJSON(data []byte) error {
	var dto libroDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}
	l.id = dto.ID
	l.titulo = dto.Titulo
	l.autor = dto.Autor
	l.categoria = dto.Categoria
	l.disponible = dto.Disponible
	return nil
}

// GestorLibros administra la colección en memoria.
type GestorLibros struct {
	catalogo []Libro
}

func NuevoGestorLibros(iniciales []Libro) *GestorLibros {
	return &GestorLibros{catalogo: iniciales}
}

func (g *GestorLibros) Agregar(l Libro) error {
	// Uso de slices.ContainsFunc para verificar duplicados de forma eficiente
	existe := slices.ContainsFunc(g.catalogo, func(item Libro) bool {
		return item.id == l.id
	})
	if existe {
		return fmt.Errorf("ya existe un libro con el ID %s", l.id)
	}
	g.catalogo = append(g.catalogo, l)
	return nil
}

func (g *GestorLibros) BuscarPorID(id string) (*Libro, error) {
	idx := slices.IndexFunc(g.catalogo, func(l Libro) bool {
		return l.id == id
	})
	if idx == -1 {
		return nil, ErrLibroNoEncontrado
	}
	return &g.catalogo[idx], nil
}

func (g *GestorLibros) ListarTodos() []Libro {
	// Retorna una copia del slice (slices.Clone) para evitar que otras partes del programa modifiquen la lista original.
	return slices.Clone(g.catalogo)
}
