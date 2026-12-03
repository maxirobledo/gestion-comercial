package cliente

import (
	"time"
)

type Cliente struct {
	DNI           string    `json:"dni"`
	Nombre        string    `json:"nombre"`
	Apellido      string    `json:"apellido"`
	Direccion     string    `json:"direccion"`
	Ciudad        string    `json:"ciudad"`
	Telefono      string    `json:"telefono"`
	Correo        string    `json:"correo"`
	FechaCreacion time.Time `json:"fechaCreacion"`
	EstaActivo    bool      `json:"estaActivo"`
}

func Crear(dni string, nombre string, apellido string, direccion string, ciudad string, telefono string, correo string) *Cliente {
	return &Cliente{
		DNI:           dni,
		Nombre:        nombre,
		Apellido:      apellido,
		Direccion:     direccion,
		Ciudad:        ciudad,
		Telefono:      telefono,
		Correo:        correo,
		FechaCreacion: time.Now(),
		EstaActivo:    true,
	}

}

func (c *Cliente) Desactivar() bool {
	if !c.EstaActivo {
		return false
	}
	c.EstaActivo = false
	return true
}

func BuscarPorDNI(clientes []Cliente, dni string) *Cliente {
	for c := range clientes {
		if clientes[c].DNI == dni {
			return &clientes[c]
		}
	}
	return nil
}
