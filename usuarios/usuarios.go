package usuarios
import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrUsuarioNoEncontrado = errors.New("usuario no registrado en el sistema")
	ErrCorreoInvalido      = errors.New("el formato del correo electrónico no es válido")
)

type Usuario struct {
	id     string
	nombre string
	correo string
	activo bool
}

type usuarioDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Activo bool   `json:"activo"`
}

func NuevoUsuario(id, nombre, correo string) (*Usuario, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(nombre) == "" {
		return nil, errors.New("ID y nombre son obligatorios")
	}
	if !strings.Contains(correo, "@") {
		return nil, ErrCorreoInvalido
	}
	return &Usuario{
		id:     strings.TrimSpace(id),
		nombre: strings.TrimSpace(nombre),
		correo: strings.TrimSpace(correo),
		activo: true,
	}, nil
}

func (u *Usuario) ID() string     { return u.id }
func (u *Usuario) Nombre() string { return u.nombre }
func (u *Usuario) Correo() string { return u.correo }
func (u *Usuario) Activo() bool   { return u.activo }

func (u Usuario) MarshalJSON() ([]byte, error) {
	return json.Marshal(usuarioDTO{
		ID: u.id, Nombre: u.nombre, Correo: u.correo, Activo: u.activo,
	})
}

func (u *Usuario) UnmarshalJSON(data []byte) error {
	var dto usuarioDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}
	u.id, u.nombre, u.correo, u.activo = dto.ID, dto.Nombre, dto.Correo, dto.Activo
	return nil
}

type GestorUsuarios struct {
	lista []Usuario
}

func NuevoGestorUsuarios(iniciales []Usuario) *GestorUsuarios {
	return &GestorUsuarios{lista: iniciales}
}

func (g *GestorUsuarios) Registrar(u Usuario) error {
	if slices.ContainsFunc(g.lista, func(item Usuario) bool { return item.id == u.id }) {
		return fmt.Errorf("el usuario con ID %s ya existe", u.id)
	}
	g.lista = append(g.lista, u)
	return nil
}

func (g *GestorUsuarios) ObtenerPorID(id string) (*Usuario, error) {
	idx := slices.IndexFunc(g.lista, func(u Usuario) bool { return u.id == id })
	if idx == -1 {
		return nil, ErrUsuarioNoEncontrado
	}
	return &g.lista[idx], nil
}

func (g *GestorUsuarios) ListarTodos() []Usuario {
	return slices.Clone(g.lista)
}
