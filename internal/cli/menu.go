package menu

import (
	"fmt"

	cliente "github.com/maxirobledo/gestion-comercial/internal/model"
)

func PresentarOpciones() {
	fmt.Println("Seleccione una opción:")
	fmt.Println("1. Crear cliente")
	fmt.Println("2. Listar todos los clientes")
	fmt.Println("3. Eliminar un cliente")
	fmt.Println("4. Buscar un cliente")
	fmt.Println("5. Modificar datos de un cliente")
	fmt.Println("9. Salir")
}

func MostrarCliente(c *cliente.Cliente) {
	fmt.Println("DNI del cliente: ", c.DNI)
	fmt.Println("Nombre: ", c.Nombre)
	fmt.Println("Apellido: ", c.Apellido)
	fmt.Println("Dirección: ", c.Direccion)
	fmt.Println("Ciudad: ", c.Ciudad)
	fmt.Println("Teléfono: ", c.Telefono)
	fmt.Println("Correo electrónico: ", c.Correo)
	fmt.Println("Activo: ", c.EstaActivo)
}
