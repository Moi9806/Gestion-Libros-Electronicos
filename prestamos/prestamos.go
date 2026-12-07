package prestamos

import (
	"errors"
	"fmt"
	"slices"
	"time"
	"LibrosElectronicos/libros"
	"LibrosElectronicos/usuarios"
)

type Prestamo struct {
	ID              string    `json:"id"`
	LibroID         string    `json:"libro_id"`
	UsuarioID       string    `json:"usuario_id"`
	FechaPrestamo   time.Time `json:"fecha_prestamo"`
	FechaDevolucion time.Time `json:"fecha_devolucion"`
	Devuelto        bool      `json:"devuelto"`
}

type GestorPrestamos struct {
	registros []Prestamo
	gLibros   *libros.GestorLibros
	gUsuarios *usuarios.GestorUsuarios
}

func NuevoGestorPrestamos(iniciales []Prestamo, gl *libros.GestorLibros, gu *usuarios.GestorUsuarios) *GestorPrestamos {
	return &GestorPrestamos{
		registros: iniciales,
		gLibros:   gl,
		gUsuarios: gu,
	}
}

// AsignarPrestamo verifica que el usuario exista y el libro esté disponible antes de crear el registro.
func (gp *GestorPrestamos) AsignarPrestamo(idPrestamo, libroID, usuarioID string, diasPlazo int) (*Prestamo, error) {
	if diasPlazo <= 0 {
		return nil, errors.New("el plazo de préstamo debe ser mayor a cero días")
	}

	usr, err := gp.gUsuarios.ObtenerPorID(usuarioID)
	if err != nil {
		return nil, fmt.Errorf("fallo al validar usuario: %w", err)
	}
	if !usr.Activo() {
		return nil, errors.New("el usuario se encuentra suspendido")
	}

	lib, err := gp.gLibros.BuscarPorID(libroID)
	if err != nil {
		return nil, fmt.Errorf("fallo al validar libro: %w", err)
	}
	if !lib.Disponible() {
		return nil, libros.ErrLibroNoDisponible
	}

	// Bloqueamos la disponibilidad del libro y generamos el préstamo con marca de tiempo
	lib.CambiarDisponibilidad(false)
	ahora := time.Now()
	nuevo := Prestamo{
		ID:              idPrestamo,
		LibroID:         libroID,
		UsuarioID:       usuarioID,
		FechaPrestamo:   ahora,
		FechaDevolucion: ahora.AddDate(0, 0, diasPlazo),
		Devuelto:        false,
	}

	gp.registros = append(gp.registros, nuevo)
	return &nuevo, nil
}

// RegistrarDevolucion marca el préstamo como finalizado y libera el libro electrónico.
func (gp *GestorPrestamos) RegistrarDevolucion(idPrestamo string) error {
	idx := slices.IndexFunc(gp.registros, func(p Prestamo) bool {
		return p.ID == idPrestamo
	})
	if idx == -1 {
		return errors.New("registro de préstamo no encontrado")
	}
	if gp.registros[idx].Devuelto {
		return errors.New("este préstamo ya fue devuelto anteriormente")
	}

	lib, err := gp.gLibros.BuscarPorID(gp.registros[idx].LibroID)
	if err == nil {
		lib.CambiarDisponibilidad(true)
	}

	gp.registros[idx].Devuelto = true
	gp.registros[idx].FechaDevolucion = time.Now()
	return nil
}

func (gp *GestorPrestamos) ListarTodos() []Prestamo {
	return slices.Clone(gp.registros)
}
