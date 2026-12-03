package fileops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	cliente "/internal/model"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

func WriteTextToFile(text string, fileName string) error {
	return os.WriteFile(fileName, []byte(text), 0644)
}

func WriteStructToFile(value any, fileName string) error {
	entry, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("no se pudo generar el JSON: %w", err)
	}

	var entries []json.RawMessage
	existing, err := os.ReadFile(fileName)
	switch {
	case err == nil:
		if bytes.HasPrefix(bytes.TrimSpace(existing), []byte("{")) && json.Valid(existing) {
			entries = []json.RawMessage{existing}
		} else if err := json.Unmarshal(existing, &entries); err != nil {
			return fmt.Errorf("no se pudo leer el JSON existente: %w", err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("no se pudo leer el archivo: %w", err)
	}

	data, err := json.MarshalIndent(append(entries, entry), "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo generar la lista JSON: %w", err)
	}

	temp, err := os.CreateTemp(filepath.Dir(fileName), ".clientes-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())

	_, writeErr := temp.Write(append(data, '\n'))
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), fileName)
}

func WriteFloatToFile(value float64, fileName string) error {
	_, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	valueString := fmt.Sprintf("%.2f\n", value)
	err = os.WriteFile(fileName, []byte(valueString), 0644)
	if err != nil {
		return fmt.Errorf("failed to write float into the file: %w", err)
	}
	return nil
}

func ReadFloatFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return 0, fmt.Errorf("failed to find file: %w", err)

	}

	var float float64
	_, err = fmt.Sscanf(string(data), "%f", &float)
	if err != nil {
		return 0, fmt.Errorf("invalid float value: %w", err)
	}

	return float, nil
}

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
