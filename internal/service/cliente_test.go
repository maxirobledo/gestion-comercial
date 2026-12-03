package service

import (
	"slices"
	"testing"
	"time"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

func TestCrearCliente(t *testing.T) {
	var clientes []cliente.Cliente
	datos := DatosCliente{
		DNI:       "12345678",
		Nombre:    "Juan",
		Apellido:  "Pérez",
		Direccion: "Calle Falsa 123",
		Ciudad:    "Ciudad",
		Telefono:  "123456789",
		Correo:    "juan.perez@example.com",
	}

	nuevoCliente, err := CrearCliente(clientes, datos)

	if err != nil {
		t.Fatalf("Error al crear cliente: %v", err)
	}

	if nuevoCliente == nil {
		t.Fatalf("Se esperaba un cliente creado, pero se obtuvo nil")
	}

	if nuevoCliente.DNI != datos.DNI {
		t.Errorf("DNI esperado: %s, obtenido: %s", datos.DNI, nuevoCliente.DNI)
	}

	if nuevoCliente.Nombre != datos.Nombre {
		t.Errorf("Nombre esperado: %s, obtenido: %s", datos.Nombre, nuevoCliente.Nombre)
	}

	if nuevoCliente.Apellido != datos.Apellido {
		t.Errorf("Apellido esperado: %s, obtenido: %s", datos.Apellido, nuevoCliente.Apellido)
	}

	if nuevoCliente.Direccion != datos.Direccion {
		t.Errorf("Direccion esperada: %s, obtenida: %s", datos.Direccion, nuevoCliente.Direccion)
	}

	if nuevoCliente.Ciudad != datos.Ciudad {
		t.Errorf("Ciudad esperada: %s, obtenida: %s", datos.Ciudad, nuevoCliente.Ciudad)
	}

	if nuevoCliente.Telefono != datos.Telefono {
		t.Errorf("Telefono esperado: %s, obtenido: %s", datos.Telefono, nuevoCliente.Telefono)
	}

	if nuevoCliente.Correo != datos.Correo {
		t.Errorf("Correo esperado: %s, obtenido: %s", datos.Correo, nuevoCliente.Correo)
	}

	if !nuevoCliente.EstaActivo {
		t.Errorf("Se esperaba que el cliente esté activo, pero no lo está")
	}

	if nuevoCliente.FechaCreacion.IsZero() {
		t.Errorf("Se esperaba que la fecha de creación esté establecida, pero es cero")
	}

}

func TestCrearClienteDNIDuplicado(t *testing.T) {
	datos := DatosCliente{
		DNI:      "12345678",
		Nombre:   "Pedro",
		Apellido: "García",
		Telefono: "123456789",
		Correo:   "pedro.garcia@example.com",
	}
	if nuevo, err := CrearCliente(nil, datos); err != nil || nuevo == nil {
		t.Fatalf("los datos de prueba deben permitir el alta sin duplicados: cliente=%v, error=%v", nuevo, err)
	}

	casos := []struct {
		nombre string
		dni    string
		activo bool
	}{
		{"cliente activo", "12345678", true},
		{"cliente inactivo", "12345678", false},
		{"DNI ingresado con espacios", " 12345678 ", true},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			clientes := []cliente.Cliente{{DNI: datos.DNI, EstaActivo: caso.activo}}
			entrada := datos
			entrada.DNI = caso.dni

			nuevo, err := CrearCliente(clientes, entrada)
			if err == nil || nuevo != nil {
				t.Fatalf("se esperaba rechazar el DNI duplicado: cliente=%v, error=%v", nuevo, err)
			}
		})
	}
}

func TestCrearClienteCamposObligatorios(t *testing.T) {
	casos := []struct {
		nombre string
		campo  func(*DatosCliente) *string
	}{
		{"DNI", func(d *DatosCliente) *string { return &d.DNI }},
		{"nombre", func(d *DatosCliente) *string { return &d.Nombre }},
		{"apellido", func(d *DatosCliente) *string { return &d.Apellido }},
		{"teléfono", func(d *DatosCliente) *string { return &d.Telefono }},
		{"correo", func(d *DatosCliente) *string { return &d.Correo }},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			datos := DatosCliente{
				DNI:      "12345678",
				Nombre:   "Juan",
				Apellido: "Pérez",
				Telefono: "123456789",
				Correo:   "juan.perez@example.com",
			}
			*caso.campo(&datos) = "   "

			nuevo, err := CrearCliente(nil, datos)
			if err == nil || nuevo != nil {
				t.Fatalf("se esperaba rechazar el campo obligatorio en blanco: cliente=%v, error=%v", nuevo, err)
			}
		})
	}
}

func TestBuscarPorDNI(t *testing.T) {
	clientes := []cliente.Cliente{
		{DNI: "12345678", EstaActivo: true},
		{DNI: "87654321", EstaActivo: false},
	}
	casos := []struct {
		nombre   string
		dni      string
		esperado *cliente.Cliente
	}{
		{"DNI con espacios", " 12345678 ", &clientes[0]},
		{"cliente inactivo", "87654321", &clientes[1]},
		{"DNI inexistente", "99999999", nil},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			encontrado := BuscarPorDNI(clientes, caso.dni)
			if caso.esperado == nil {
				if encontrado != nil {
					t.Fatalf("se esperaba nil, se obtuvo %+v", encontrado)
				}
				return
			}
			if encontrado == nil || *encontrado != *caso.esperado {
				t.Fatalf("se esperaba %+v, se obtuvo %+v", caso.esperado, encontrado)
			}
		})
	}
}

func TestModificarClienteEdicionParcial(t *testing.T) {
	original := []cliente.Cliente{
		{
			DNI:           "12345678",
			Nombre:        "Juan",
			Apellido:      "Pérez",
			Direccion:     "Calle Falsa 123",
			Ciudad:        "Ciudad",
			Telefono:      "123456789",
			Correo:        "juan.perez@example.com",
			FechaCreacion: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
			EstaActivo:    true,
		},
		{DNI: "87654321", Nombre: "Otro"},
	}
	clientes := slices.Clone(original)
	esperados := slices.Clone(original)
	esperados[0].Telefono = "987654321"

	actualizados, err := ModificarCliente(clientes, " 12345678 ", DatosCliente{
		Telefono: " 987654321 ",
		Nombre:   " ",
	})
	if err != nil {
		t.Fatalf("modificar cliente: %v", err)
	}
	if !slices.Equal(actualizados, esperados) {
		t.Errorf("clientes actualizados = %+v, se esperaba %+v", actualizados, esperados)
	}
	if !slices.Equal(clientes, original) {
		t.Errorf("la edición modificó el slice original: %+v", clientes)
	}
}

func TestModificarClienteRechazaCambios(t *testing.T) {
	casos := []struct {
		nombre string
		dni    string
		correo string
	}{
		{"DNI vacío", "  ", "juan.perez@example.com"},
		{"DNI inexistente", "99999999", "juan.perez@example.com"},
		{"registro resultante sin correo", "12345678", ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			original := cliente.Cliente{
				DNI: "12345678", Nombre: "Juan", Apellido: "Pérez",
				Telefono: "123456789", Correo: caso.correo, EstaActivo: true,
			}
			clientes := []cliente.Cliente{original}

			actualizados, err := ModificarCliente(clientes, caso.dni, DatosCliente{Nombre: "Otro nombre"})
			if err == nil || actualizados != nil {
				t.Fatalf("se esperaba rechazar la edición: clientes=%+v, error=%v", actualizados, err)
			}
			if clientes[0] != original {
				t.Errorf("la edición rechazada modificó el cliente original: %+v", clientes[0])
			}
		})
	}
}

func TestEliminarClienteBajaLogica(t *testing.T) {
	original := []cliente.Cliente{
		{DNI: "12345678", Nombre: "Juan", EstaActivo: true},
		{DNI: "87654321", Nombre: "Otro", EstaActivo: true},
	}
	clientes := slices.Clone(original)
	esperados := slices.Clone(original)
	esperados[0].EstaActivo = false

	actualizados, err := EliminarCliente(clientes, " 12345678 ")
	if err != nil {
		t.Fatalf("dar de baja al cliente: %v", err)
	}
	if !slices.Equal(actualizados, esperados) {
		t.Errorf("clientes actualizados = %+v, se esperaba %+v", actualizados, esperados)
	}
	if !slices.Equal(clientes, original) {
		t.Errorf("la baja modificó el slice original: %+v", clientes)
	}
}

func TestEliminarClienteRechazaBaja(t *testing.T) {
	casos := []struct {
		nombre string
		dni    string
		activo bool
	}{
		{"DNI vacío", "  ", true},
		{"DNI inexistente", "99999999", true},
		{"cliente ya inactivo", "12345678", false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			original := cliente.Cliente{DNI: "12345678", EstaActivo: caso.activo}
			clientes := []cliente.Cliente{original}

			actualizados, err := EliminarCliente(clientes, caso.dni)
			if err == nil || actualizados != nil {
				t.Fatalf("se esperaba rechazar la baja: clientes=%+v, error=%v", actualizados, err)
			}
			if clientes[0] != original {
				t.Errorf("la baja rechazada modificó el cliente original: %+v", clientes[0])
			}
		})
	}
}
