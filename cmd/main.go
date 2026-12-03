package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	menu "github.com/maxirobledo/gestion-comercial/internal/cli"
	"github.com/maxirobledo/gestion-comercial/internal/fileops"
	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
	service "github.com/maxirobledo/gestion-comercial/internal/service"
)

func main() {

	const rutaClientes = "data/clientes.json"
	lector := bufio.NewReader(os.Stdin)
	var clienteActual, clienteEncontrado *cliente.Cliente
	var dniBuscado string

	clientes, err := fileops.CargarClientes(rutaClientes)
	if err != nil {
		log.Fatalf("[ERROR] no se pudieron cargar los clientes: %v", err)
	}

	fmt.Println("Módulo de clientes")

	for {
		menu.PresentarOpciones()
		opcion, err := leerEntrada(lector, "Ingrese una opción: ")
		if err != nil {
			log.Fatalf("[ERROR] %v", err)
		}

		switch strings.TrimSpace(opcion) {
		case "1":
			dni, nombre, apellido, direccion, ciudad, telefono, correo, err := obtenerDatosCliente(lector)
			if err != nil {
				log.Fatalf("[ERROR] %v", err)
			}

			nuevoCliente, err := service.CrearCliente(clientes, service.DatosCliente{
				DNI:       dni,
				Nombre:    nombre,
				Apellido:  apellido,
				Direccion: direccion,
				Ciudad:    ciudad,
				Telefono:  telefono,
				Correo:    correo,
			})
			if err != nil {
				log.Printf("[ERROR] %v", err)
				continue
			}

			if err := fileops.WriteStructToFile(nuevoCliente, rutaClientes); err != nil {
				log.Printf("[ERROR] no se pudo guardar el cliente: %v", err)
				continue
			}
			clienteActual = nuevoCliente
			clientes = append(clientes, *clienteActual)
			fmt.Println("Se creo un cliente exitosamente!")
		case "2":
			// if clienteActual == nil {
			// 	fmt.Println("Cliente inexistente.")
			// 	continue
			// }
			// menu.MostrarCliente(clienteActual)
		case "3":
			dniBuscado, err := leerEntrada(lector, "Ingrese el DNI del cliente que desea eliminar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el DNI: %v", err)
				continue
			}

			actualizados := slices.Clone(clientes)
			encontrado := cliente.BuscarPorDNI(actualizados, strings.TrimSpace(dniBuscado))
			if encontrado == nil {
				fmt.Println("Cliente inexistente.")
				continue
			}
			if !encontrado.Desactivar() {
				fmt.Println("El cliente ya está eliminado.")
				continue
			}

			if err := fileops.GuardarClientes(rutaClientes, actualizados); err != nil {
				log.Printf("[ERROR] no se pudo guardar la baja del cliente: %v", err)
				continue
			}

			clientes = actualizados
			if clienteActual != nil && clienteActual.DNI == encontrado.DNI {
				*clienteActual = *encontrado
			}
			fmt.Println("Cliente eliminado.")
		case "4":
			dniBuscado, err = leerEntrada(lector, "Ingrese el DNI del cliente que desea buscar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el dni: %v", err)
				continue
			}

			clienteEncontrado = cliente.BuscarPorDNI(clientes, strings.TrimSpace(dniBuscado))
			if clienteEncontrado == nil {
				fmt.Println("Cliente inexistente")
			} else {
				menu.MostrarCliente(clienteEncontrado)
			}
		case "5":
			dniBuscado, err := leerEntrada(lector, "Ingrese el DNI del cliente que desea modificar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el DNI: %v", err)
				continue
			}

			actualizados := slices.Clone(clientes)
			encontrado := cliente.BuscarPorDNI(actualizados, strings.TrimSpace(dniBuscado))
			if encontrado == nil {
				fmt.Println("Cliente inexistente")
				continue
			}

			editado, err := leerCambiosCliente(lector, *encontrado)
			if err != nil {
				log.Printf("[ERROR] no se pudieron leer los cambios: %v", err)
				continue
			}
			err = service.ValidarDatosCliente(editado)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				continue
			}
			*encontrado = editado

			if err := fileops.GuardarClientes(rutaClientes, actualizados); err != nil {
				log.Printf("[ERROR] no se pudieron guardar los cambios: %v", err)
				continue
			}

			clientes = actualizados
			if clienteActual != nil && clienteActual.DNI == editado.DNI {
				*clienteActual = editado
			}
			fmt.Println("Cliente actualizado.")
		case "9":
			fmt.Println("¡Adiós!")
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func obtenerDatosCliente(lector *bufio.Reader) (string, string, string, string, string, string, string, error) {
	campos := [...]string{
		"DNI del cliente: ",
		"Nombre: ",
		"Apellido: ",
		"Dirección: ",
		"Ciudad: ",
		"Teléfono: ",
		"Correo electrónico: ",
	}
	var valores [len(campos)]string
	for i, campo := range campos {
		valor, err := leerEntrada(lector, campo)
		if err != nil {
			return "", "", "", "", "", "", "", err
		}
		valores[i] = valor
	}

	return valores[0], valores[1], valores[2], valores[3], valores[4], valores[5], valores[6], nil
}

func leerCambiosCliente(lector *bufio.Reader, c cliente.Cliente) (cliente.Cliente, error) {
	fmt.Println("Presioná Enter para conservar el valor actual.")

	campos := []struct {
		nombre string
		valor  *string
	}{
		{"Nombre", &c.Nombre},
		{"Apellido", &c.Apellido},
		{"Dirección", &c.Direccion},
		{"Ciudad", &c.Ciudad},
		{"Teléfono", &c.Telefono},
		{"Correo electrónico", &c.Correo},
	}

	for _, campo := range campos {
		prompt := fmt.Sprintf("%s [%s]: ", campo.nombre, *campo.valor)
		entrada, err := leerEntrada(lector, prompt)
		if err != nil {
			return c, err
		}
		if valor := strings.TrimSpace(entrada); valor != "" {
			*campo.valor = valor
		}
	}

	return c, nil
}

func leerEntrada(lector *bufio.Reader, campo string) (string, error) {
	fmt.Print(campo)
	texto, err := lector.ReadString('\n')

	if err != nil {
		return "", err
	}

	texto = strings.TrimRight(texto, "\r\n")
	return texto, nil
}
