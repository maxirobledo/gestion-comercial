package fileops

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

func TestGuardarYCargarClientes(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "clientes.json")
	esperados := []cliente.Cliente{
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
		{DNI: "87654321", Nombre: "Otro", EstaActivo: false},
	}

	if err := GuardarClientes(ruta, esperados); err != nil {
		t.Fatalf("guardar clientes: %v", err)
	}
	cargados, err := CargarClientes(ruta)
	if err != nil {
		t.Fatalf("cargar clientes: %v", err)
	}
	if !slices.Equal(cargados, esperados) {
		t.Fatalf("clientes cargados = %+v, se esperaba %+v", cargados, esperados)
	}

	esperados[0].EstaActivo = false
	if err := GuardarClientes(ruta, esperados); err != nil {
		t.Fatalf("guardar la baja: %v", err)
	}
	cargados, err = CargarClientes(ruta)
	if err != nil {
		t.Fatalf("cargar después de la baja: %v", err)
	}
	if !slices.Equal(cargados, esperados) {
		t.Errorf("clientes cargados después de la baja = %+v, se esperaba %+v", cargados, esperados)
	}
}

func TestCargarClientesArchivoInexistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "clientes.json")
	clientes, err := CargarClientes(ruta)
	if err != nil || len(clientes) != 0 {
		t.Fatalf("se esperaba una colección vacía: clientes=%+v, error=%v", clientes, err)
	}
}

func TestCargarClientesFormatoAnterior(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "clientes.json")
	legacy := []byte(`{"dni":"12345678","nombre":"Juan","estaActivo":true}`)
	if err := os.WriteFile(ruta, legacy, 0600); err != nil {
		t.Fatalf("preparar el JSON de prueba: %v", err)
	}

	clientes, err := CargarClientes(ruta)
	if err != nil {
		t.Fatalf("cargar cliente del formato anterior: %v", err)
	}
	esperados := []cliente.Cliente{{DNI: "12345678", Nombre: "Juan", EstaActivo: true}}
	if !slices.Equal(clientes, esperados) {
		t.Errorf("clientes cargados = %+v, se esperaba %+v", clientes, esperados)
	}
}

func TestCargarClientesJSONInvalido(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "clientes.json")
	if err := os.WriteFile(ruta, []byte("[{"), 0600); err != nil {
		t.Fatalf("preparar el JSON de prueba: %v", err)
	}
	if clientes, err := CargarClientes(ruta); err == nil || clientes != nil {
		t.Errorf("se esperaba un error de lectura: clientes=%+v, error=%v", clientes, err)
	}
}

func TestGuardarClientesDirectorioInexistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sin-directorio", "clientes.json")
	if err := GuardarClientes(ruta, []cliente.Cliente{{DNI: "12345678"}}); err == nil {
		t.Fatal("se esperaba un error al guardar en un directorio inexistente")
	}
}
