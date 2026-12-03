package service

import (
	"errors"
	"slices"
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
	if BuscarPorDNI(clientes, nuevo.DNI) != nil {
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

func EliminarCliente(clientes []cliente.Cliente, dni string) ([]cliente.Cliente, error) {
	dni = strings.TrimSpace(dni)
	if dni == "" {
		return nil, errors.New("el DNI no puede estar vacío")
	}

	actualizados := slices.Clone(clientes)
	encontrado := BuscarPorDNI(actualizados, dni)
	if encontrado == nil {
		return nil, errors.New("cliente inexistente")
	}
	if !encontrado.Desactivar() {
		return nil, errors.New("el cliente ya está eliminado")
	}

	return actualizados, nil
}

func ModificarCliente(clientes []cliente.Cliente, dni string, nuevosDatos DatosCliente) ([]cliente.Cliente, error) {
	dni = strings.TrimSpace(dni)
	if dni == "" {
		return nil, errors.New("el DNI no puede estar vacío")
	}

	actualizados := slices.Clone(clientes)
	encontrado := BuscarPorDNI(actualizados, dni)
	if encontrado == nil {
		return nil, errors.New("cliente inexistente")
	}

	campos := []struct {
		actual *string
		nuevo  string
	}{
		{&encontrado.Nombre, nuevosDatos.Nombre},
		{&encontrado.Apellido, nuevosDatos.Apellido},
		{&encontrado.Direccion, nuevosDatos.Direccion},
		{&encontrado.Ciudad, nuevosDatos.Ciudad},
		{&encontrado.Telefono, nuevosDatos.Telefono},
		{&encontrado.Correo, nuevosDatos.Correo},
	}
	for _, campo := range campos {
		if valor := strings.TrimSpace(campo.nuevo); valor != "" {
			*campo.actual = valor
		}
	}

	if err := ValidarDatosCliente(*encontrado); err != nil {
		return nil, err
	}
	return actualizados, nil
}

func BuscarPorDNI(clientes []cliente.Cliente, dni string) *cliente.Cliente {
	dni = strings.TrimSpace(dni)
	for c := range clientes {
		if clientes[c].DNI == dni {
			return &clientes[c]
		}
	}
	return nil
}
