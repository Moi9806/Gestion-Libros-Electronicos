package almacenamiento

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Repositorio establece las reglas que debe seguir cualquier sistema para guardar y obtener información.
// De esta manera, el programa no depende de una forma específica de almacenar los datos.

type Repositorio interface {
	Guardar(datos any) error
	Cargar(destino any) error
}

// ArchivoJSON encapsula la ruta del archivo en disco
type ArchivoJSON struct {
	ruta string
}

// NuevoArchivoJSON actúa como constructor controlado para inicializar la estructura encapsulada.
func NuevoArchivoJSON(ruta string) (*ArchivoJSON, error) {
	if ruta == " " {
		return nil, errors.New("la ruta del archivo no puede estar vacia")
	}
	return &ArchivoJSON{ruta: ruta}, nil
}

// Guardar convierte la información a formato JSON y la almacena en un archivo.
func (a *ArchivoJSON) Guardar(datos any) error {

	// MarshalIndent formatea el JSON con sangría para que sea legible en los archivos de la carpeta /datos

	bytes, err := json.MarshalIndent(datos, "", "  ")
	if err != nil {
		return fmt.Errorf("error al serializar datos a JSON: %w", err)
	}

	// Escribe el archivo con permisos 0644 (lectura/escritura para el propietario, lectura para otros)
	if err := os.WriteFile(a.ruta, bytes, 0644); err != nil {
		return fmt.Errorf("error al escribir en el archivo %s: %w", a.ruta, err)
	}
	return nil
}

// Cargar lee los datos del archivo JSON y los guarda en la variable indicada.

func (a *ArchivoJSON) Cargar(destino any) error {
	bytes, err := os.ReadFile(a.ruta)
	if err != nil {
		// Si el archivo aún no existe, no lo tratamos como error crítico; se inicializa vacío
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("error al leer el archivo %s: %w", a.ruta, err)
	}

	if len(bytes) == 0 {
		return nil
	}

	if err := json.Unmarshal(bytes, destino); err != nil {
		return fmt.Errorf("error al deserializar JSON desde %s: %w", a.ruta, err)
	}
	return nil
}
