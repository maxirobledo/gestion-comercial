package cliente

import (
	"fmt"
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

func Crear(dni string, nombre string, apellido string, direccion string, ciudad string, telefono string, correo string) (*Cliente, error) {

	if dni == "" || nombre == "" || apellido == "" || telefono == "" || correo == "" {
		return nil, fmt.Errorf("Los campos DNI, nombre, apellido, telefono y correo son obligatorios")
	}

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
	}, nil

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
