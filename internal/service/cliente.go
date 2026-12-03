package service

import (
	"errors"
	"strings"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

type DatosCliente struct {
	DNI, Nombre, Apellido, Direccion, Ciudad, Telefono, Correo string
}

func CrearCliente(clientes []cliente.Cliente, datos DatosCliente) (*cliente.Cliente, error) {
	nuevo := cliente.Crear(
		strings.TrimSpace(datos.DNI),
		strings.TrimSpace(datos.Nombre),
		strings.TrimSpace(datos.Apellido),
		strings.TrimSpace(datos.Direccion),
		strings.TrimSpace(datos.Ciudad),
		strings.TrimSpace(datos.Telefono),
		strings.TrimSpace(datos.Correo),
	)

	if err := ValidarDatosCliente(*nuevo); err != nil {
		return nil, err
	}
	if cliente.BuscarPorDNI(clientes, nuevo.DNI) != nil {
		return nil, errors.New("el DNI ya está registrado")
	}

	return nuevo, nil
}

func ValidarDatosCliente(c cliente.Cliente) error {
	if strings.TrimSpace(c.DNI) == "" ||
		strings.TrimSpace(c.Nombre) == "" ||
		strings.TrimSpace(c.Apellido) == "" ||
		strings.TrimSpace(c.Telefono) == "" ||
		strings.TrimSpace(c.Correo) == "" {
		return errors.New("DNI, nombre, apellido, teléfono y correo son obligatorios")
	}
	return nil
}
