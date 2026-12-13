package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"LibrosElectronicos/almacenamiento"
	"LibrosElectronicos/busqueda"
	"LibrosElectronicos/libros"
	"LibrosElectronicos/prestamos"
	"LibrosElectronicos/reportes"
	"LibrosElectronicos/usuarios"
)

// responderJSON centraliza el envío de respuestas HTTP en formato JSON y códigos de estado.
func responderJSON(w http.ResponseWriter, codigo int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(payload)
}

func main() {
	// 1. Inicialización de repositorios (uso de interfaz almacenamiento.Repositorio)
	repoLibros, err := almacenamiento.NuevoArchivoJSON("datos/libros.json")
	if err != nil {
		panic(err)
	}
	repoUsuarios, _ := almacenamiento.NuevoArchivoJSON("datos/usuarios.json")
	repoPrestamos, _ := almacenamiento.NuevoArchivoJSON("datos/prestamos.json")

	// 2. Carga inicial de datos desde disco
	var listaLibros []libros.Libro
	var listaUsuarios []usuarios.Usuario
	var listaPrestamos []prestamos.Prestamo

	if err := repoLibros.Cargar(&listaLibros); err != nil {
		fmt.Println("Advertencia cargando libros:", err)
	}
	_ = repoUsuarios.Cargar(&listaUsuarios)
	_ = repoPrestamos.Cargar(&listaPrestamos)

	// 3. Instanciación de gestores y motor de búsqueda (interfaz busqueda.Buscador)
	gLibros := libros.NuevoGestorLibros(listaLibros)
	gUsuarios := usuarios.NuevoGestorUsuarios(listaUsuarios)
	gPrestamos := prestamos.NuevoGestorPrestamos(listaPrestamos, gLibros, gUsuarios)
	var motorBusqueda busqueda.Buscador = busqueda.NuevoMotorBusqueda(gLibros)

	// 4. Definición de rutas HTTP (Servicios WEB)
	mux := http.NewServeMux()

	// Endpoint: Listar o crear libros
	mux.HandleFunc("/api/libros", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			responderJSON(w, http.StatusOK, gLibros.ListarTodos())

		case http.MethodPost:
			var req struct {
				ID        string `json:"id"`
				Titulo    string `json:"titulo"`
				Autor     string `json:"autor"`
				Categoria string `json:"categoria"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON mal formado"})
				return
			}
			nuevoLibro, err := libros.NuevoLibro(req.ID, req.Titulo, req.Autor, req.Categoria)
			if err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := gLibros.Agregar(*nuevoLibro); err != nil {
				responderJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			_ = repoLibros.Guardar(gLibros.ListarTodos())
			responderJSON(w, http.StatusCreated, nuevoLibro)

		default:
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
		}
	})

	// Endpoint: Búsqueda de libros (/api/buscar?q=go)
	mux.HandleFunc("/api/buscar", func(w http.ResponseWriter, r *http.Request) {
		criterio := r.URL.Query().Get("q")
		resultados, err := motorBusqueda.BuscarPorTexto(criterio)
		if err != nil {
			responderJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, resultados)
	})

	// Endpoint: Registrar usuario
	mux.HandleFunc("/api/usuarios", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			responderJSON(w, http.StatusOK, gUsuarios.ListarTodos())
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				ID     string `json:"id"`
				Nombre string `json:"nombre"`
				Correo string `json:"correo"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
				return
			}
			u, err := usuarios.NuevoUsuario(req.ID, req.Nombre, req.Correo)
			if err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := gUsuarios.Registrar(*u); err != nil {
				responderJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			_ = repoUsuarios.Guardar(gUsuarios.ListarTodos())
			responderJSON(w, http.StatusCreated, u)
		}
	})

	// Endpoint: Listar (GET) y Asignar (POST) préstamos
	mux.HandleFunc("/api/prestamos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			responderJSON(w, http.StatusOK, gPrestamos.ListarTodos())
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				ID        string `json:"id"`
				LibroID   string `json:"libro_id"`
				UsuarioID string `json:"usuario_id"`
				Dias      int    `json:"dias"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
				return
			}
			p, err := gPrestamos.AsignarPrestamo(req.ID, req.LibroID, req.UsuarioID, req.Dias)
			if err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			// Persistimos tanto los préstamos como el cambio de disponibilidad del libro
			_ = repoPrestamos.Guardar(gPrestamos.ListarTodos())
			_ = repoLibros.Guardar(gLibros.ListarTodos())
			responderJSON(w, http.StatusCreated, p)
		}
	})
	// Endpoint: Registrar devolución de préstamo
	mux.HandleFunc("/api/prestamos/devolver", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use el método PUT"})
			return
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		if err := gPrestamos.RegistrarDevolucion(req.ID); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		_ = repoLibros.Guardar(gLibros.ListarTodos())
		_ = repoPrestamos.Guardar(gPrestamos.ListarTodos())

		responderJSON(w, http.StatusOK, map[string]string{
			"mensaje": "devolución registrada correctamente",
			"id":      req.ID,
		})
	})

	// Endpoint: Reportes estadísticos
	mux.HandleFunc("/api/reportes", func(w http.ResponseWriter, r *http.Request) {
		resumen := reportes.GenerarResumen(gLibros, gUsuarios, gPrestamos)
		responderJSON(w, http.StatusOK, resumen)
	})

	fmt.Println("Servidor de Biblioteca Electrónica activo en http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("Error al iniciar servidor:", err)
	}
}
