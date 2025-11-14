package main

import (
	"fmt"

	"github.com/freneklopez/developer-junior/contacts"
)

func showMenu() {
	fmt.Println("Teclea del 1 al 5:\n 1 Agregar un nuevo contacto.\n 2 Lista de contactos.\n 3 Actualizar contacto.\n 4 Eliminar contacto.\n 5 Salir.")
}

func main() {

	for {
		showMenu()
		choise := contacts.GetInput("Selecciones una opcion del 1 al 5: ")

		switch choise {
		case "1":
			fmt.Println("Agregar contacto. ")
			contacts.AddCont()
		case "2":
			fmt.Println("Lista de contactos. ")
			contacts.ListCont()
		case "3":
			contacts.UpDateCont(&contacts.Contacts)
		case "4":
			fmt.Println("Eliminar un contacto. ")
			contacts.DeleteCont(&contacts.Contacts)
		case "5":
			fmt.Println("Saliendos ")
			return
		default:
			fmt.Println("Opcion invalida ingrese del 1 al 5")
		}
	}

}
