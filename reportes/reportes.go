package reportes

import (
	"slices"
	"strings"

	"LibrosElectronicos/libros"
	"LibrosElectronicos/prestamos"
	"LibrosElectronicos/usuarios"
)

type EstadisticasGenerales struct {
	TotalLibros        int            `json:"total_libros"`
	LibrosDisponibles  int            `json:"libros_disponibles"`
	LibrosPrestados    int            `json:"libros_prestados"`
	TotalUsuarios      int            `json:"total_usuarios"`
	PrestamosActivos   int            `json:"prestamos_activos"`
	LibrosPorCategoria map[string]int `json:"libros_por_categoria"`
}

// GenerarResumen calcula métricas en tiempo real a partir de los gestores del sistema.
func GenerarResumen(gl *libros.GestorLibros, gu *usuarios.GestorUsuarios, gp *prestamos.GestorPrestamos) EstadisticasGenerales {
	todosLibros := gl.ListarTodos()
	todosPrestamos := gp.ListarTodos()

	// Ordenamos una copia de los libros alfabéticamente por título usando el paquete slices
	slices.SortFunc(todosLibros, func(a, b libros.Libro) int {
		return strings.Compare(strings.ToLower(a.Titulo()), strings.ToLower(b.Titulo()))
	})

	disponibles := 0
	porCategoria := make(map[string]int)
	for _, l := range todosLibros {
		if l.Disponible() {
			disponibles++
		}
		porCategoria[l.Categoria()]++
	}

	activos := 0
	for _, p := range todosPrestamos {
		if !p.Devuelto {
			activos++
		}
	}

	return EstadisticasGenerales{
		TotalLibros:        len(todosLibros),
		LibrosDisponibles:  disponibles,
		LibrosPrestados:    len(todosLibros) - disponibles,
		TotalUsuarios:      len(gu.ListarTodos()),
		PrestamosActivos:   activos,
		LibrosPorCategoria: porCategoria,
	}
}
