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
			datos, err := obtenerDatosCliente(lector)
			if err != nil {
				log.Fatalf("[ERROR] %v", err)
			}

			nuevoCliente, err := service.CrearCliente(clientes, datos)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				continue
			}

			actualizados := append(slices.Clone(clientes), *nuevoCliente)

			if err := fileops.GuardarClientes(rutaClientes, actualizados); err != nil {
				log.Printf("[ERROR] no se pudo guardar el cliente: %v", err)
				continue
			}

			clientes = actualizados
			fmt.Println("Se creo un cliente exitosamente!")
		case "2":
			if len(clientes) == 0 {
				fmt.Println("No hay clientes registrados.")
				continue
			}

			for i := range clientes {
				menu.MostrarCliente(&clientes[i])
			}
		case "3":
			dni, err := leerEntrada(lector, "Ingrese el DNI del cliente que desea eliminar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el DNI: %v", err)
				continue
			}

			actualizados, err := service.EliminarCliente(clientes, dni)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				continue
			}

			if err := fileops.GuardarClientes(rutaClientes, actualizados); err != nil {
				log.Printf("[ERROR] no se pudo guardar la baja del cliente: %v", err)
				continue
			}

			clientes = actualizados
			fmt.Println("Cliente eliminado.")

		case "4":
			dni, err := leerEntrada(lector, "Ingrese el DNI del cliente que desea buscar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el dni: %v", err)
				continue
			}

			clienteEncontrado := cliente.BuscarPorDNI(clientes, strings.TrimSpace(dni))
			if clienteEncontrado == nil {
				fmt.Println("Cliente inexistente")
			} else {
				menu.MostrarCliente(clienteEncontrado)
			}
		case "5":
			dni, err := leerEntrada(lector, "Ingrese el DNI del cliente que desea modificar: ")
			if err != nil {
				log.Printf("[ERROR] no se pudo leer el DNI: %v", err)
				continue
			}

			actual := cliente.BuscarPorDNI(clientes, strings.TrimSpace(dni))
			if actual == nil {
				fmt.Println("Cliente inexistente.")
				continue
			}

			nuevosDatos, err := leerCambiosCliente(lector, *actual)
			if err != nil {
				log.Printf("[ERROR] no se pudieron leer los cambios: %v", err)
				continue
			}

			actualizados, err := service.ModificarCliente(clientes, dni, nuevosDatos)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				continue
			}

			if err := fileops.GuardarClientes(rutaClientes, actualizados); err != nil {
				log.Printf("[ERROR] no se pudieron guardar los cambios: %v", err)
				continue
			}

			clientes = actualizados
			fmt.Println("Cliente actualizado.")
		case "9":
			fmt.Println("¡Adiós!")
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func obtenerDatosCliente(lector *bufio.Reader) (service.DatosCliente, error) {
	var datos service.DatosCliente
	campos := [...]struct {
		prompt  string
		destino *string
	}{
		{"DNI del cliente: ", &datos.DNI},
		{"Nombre: ", &datos.Nombre},
		{"Apellido: ", &datos.Apellido},
		{"Dirección: ", &datos.Direccion},
		{"Ciudad: ", &datos.Ciudad},
		{"Teléfono: ", &datos.Telefono},
		{"Correo electrónico: ", &datos.Correo},
	}
	for _, campo := range campos {
		valor, err := leerEntrada(lector, campo.prompt)
		if err != nil {
			return service.DatosCliente{}, err
		}
		*campo.destino = valor
	}

	return datos, nil
}

func leerCambiosCliente(lector *bufio.Reader, actual cliente.Cliente) (service.DatosCliente, error) {
	fmt.Println("Presioná Enter para conservar el valor actual.")

	var datos service.DatosCliente
	campos := []struct {
		nombre  string
		actual  string
		destino *string
	}{
		{"Nombre", actual.Nombre, &datos.Nombre},
		{"Apellido", actual.Apellido, &datos.Apellido},
		{"Dirección", actual.Direccion, &datos.Direccion},
		{"Ciudad", actual.Ciudad, &datos.Ciudad},
		{"Teléfono", actual.Telefono, &datos.Telefono},
		{"Correo electrónico", actual.Correo, &datos.Correo},
	}

	for _, campo := range campos {
		prompt := fmt.Sprintf("%s [%s]: ", campo.nombre, campo.actual)
		entrada, err := leerEntrada(lector, prompt)
		if err != nil {
			return service.DatosCliente{}, err
		}
		*campo.destino = entrada
	}

	return datos, nil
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
