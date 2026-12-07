package busqueda

import (
	"LibrosElectronicos/libros"
	"errors"
	"strings"
)

// Buscador define el contrato polimórfico para motores de búsqueda del sistema.
type Buscador interface {
	BuscarPorTexto(criterio string) ([]libros.Libro, error)
}

type MotorBusqueda struct {
	gestor *libros.GestorLibros
}

func NuevoMotorBusqueda(g *libros.GestorLibros) *MotorBusqueda {
	return &MotorBusqueda{gestor: g}
}

// BuscarPorTexto filtra libros comparando título, autor o categoría sin distinguir mayúsculas.
func (m *MotorBusqueda) BuscarPorTexto(criterio string) ([]libros.Libro, error) {
	termino := strings.ToLower(strings.TrimSpace(criterio))
	if termino == "" {
		return nil, errors.New("el criterio de búsqueda no puede estar vacío")
	}

	var resultados []libros.Libro
	for _, l := range m.gestor.ListarTodos() {
		if strings.Contains(strings.ToLower(l.Titulo()), termino) ||
			strings.Contains(strings.ToLower(l.Autor()), termino) ||
			strings.Contains(strings.ToLower(l.Categoria()), termino) {
			resultados = append(resultados, l)
		}
	}

	if len(resultados) == 0 {
		return nil, errors.New("no se encontraron coincidencias para la búsqueda")
	}
	return resultados, nil
}
