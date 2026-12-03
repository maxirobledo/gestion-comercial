package fileops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

func CargarClientes(ruta string) ([]cliente.Cliente, error) {
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}

	if bytes.HasPrefix(bytes.TrimSpace(datos), []byte("{")) {
		var registro cliente.Cliente
		if err := json.Unmarshal(datos, &registro); err != nil {
			return nil, fmt.Errorf("no se pudo decodificar %s: %w", ruta, err)
		}
		return []cliente.Cliente{registro}, nil
	}

	var clientes []cliente.Cliente
	if err := json.Unmarshal(datos, &clientes); err != nil {
		return nil, fmt.Errorf("no se pudo decodificar %s: %w", ruta, err)
	}

	return clientes, nil
}

func GuardarClientes(ruta string, clientes []cliente.Cliente) error {
	datos, err := json.MarshalIndent(clientes, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo generar el JSON: %w", err)
	}
	return reemplazarArchivo(ruta, datos)
}

func reemplazarArchivo(ruta string, datos []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(ruta), ".clientes-*.tmp")
	if err != nil {
		return fmt.Errorf("no se pudo crear el archivo temporal: %w", err)
	}
	defer os.Remove(temp.Name())

	_, errEscritura := temp.Write(append(datos, '\n'))
	if err := errors.Join(errEscritura, temp.Close()); err != nil {
		return fmt.Errorf("no se pudo guardar el JSON temporal: %w", err)
	}

	if err := os.Rename(temp.Name(), ruta); err != nil {
		return fmt.Errorf("no se pudo reemplazar %s: %w", ruta, err)
	}
	return nil
}
