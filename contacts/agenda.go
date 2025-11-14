package contacts

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Contact struct {
	ID       int
	Name     string
	LastName string
	Phone    string
	Email    string
}

var Contacts []Contact

var NextID int = 1

// Slice agenda
func SliceAgenda() {
	for i := 0; i < len(Contacts); i++ {
		contact := Contacts[i]
		fmt.Printf("ID: %d | Nombre: %s | Email: %s | Teléfono: %s\n",
			contact.ID, contact.Name, contact.Email, contact.Phone)
	}
}

// Obtener entrada datos
func GetInput(promt string) string {
	fmt.Print(promt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Dato invalido", err)
		return ""
	}
	return strings.TrimSpace(input)
}

// Agregar un nuevo contacto(1)
func AddCont() {
	var name, lastName, email string
	var phone string
	fmt.Println("Nombre: ")
	fmt.Scanln(&name)
	fmt.Println("Apellido: ")
	fmt.Scanln(&lastName)
	fmt.Println("Telefono: ")
	fmt.Scanln(&phone)
	fmt.Println("Email: ")
	fmt.Scanln(&email)

	newContacto := Contact{
		ID:       NextID,
		Name:     name,
		LastName: lastName,
		Phone:    phone,
		Email:    email,
	}

	Contacts = append(Contacts, newContacto)
	fmt.Printf("\n✅ Contacto '%s' añadido con ID: %d\n", name, NextID)

	NextID++

}

// Lista de contactos(2)
func ListCont() {
	if len(Contacts) == 0 {
		fmt.Println("\n⚠️ Aun no hay ningun contacto")
		return

	} else {
		fmt.Printf("Hay %d contactos de la agenda \n", len(Contacts))
		SliceAgenda()
	}
}

// Actualizar contactos(3)
func UpDateCont(contacts *[]Contact) {

	//Muestra la agenda
	SliceAgenda()

	fmt.Print("Ingresa el ID que desea actualizar: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error leyendo la ID:", err)
		return
	}
	input = strings.TrimSpace(input)

	actContact, err := strconv.Atoi(input)

	if err != nil {
		fmt.Println("Error debe ingresar un ID valido.")
		return
	}

	//Buscando indice en contactos
	index := -1
	for i, contacto := range *contacts {
		if contacto.ID == actContact {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Println("No se encontró ningún contacto con ese ID")
		return
	}

	fmt.Println("Nuevo nombre: ")
	newName, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error leyendo nombre")
		return
	}
	newName = strings.TrimSpace(newName)

	fmt.Println("Nuevo apellido: ")
	newLastName, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error leyendo apellido")
		return
	}
	newLastName = strings.TrimSpace(newLastName)

	fmt.Println("Nuevo telefono: ")
	newPhone, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error leyendo numero")
		return
	}
	newPhone = strings.TrimSpace(newPhone)

	fmt.Println("Nuevo email: ")
	newEmail, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error leyendo email")
		return
	}
	newEmail = strings.TrimSpace(newEmail)

	//Actualizar contacto
	(*contacts)[index].Name = newName
	(*contacts)[index].LastName = newLastName
	(*contacts)[index].Phone = newPhone
	(*contacts)[index].Email = newEmail

	fmt.Println("Contacto actualizado exitosamente...")

	fmt.Print("Presiona Enter para continuar")
	var act string
	fmt.Scanln(&act)

}

// Elimina un contacto(4)
func DeleteCont(Contacts *[]Contact) {
	SliceAgenda()

	fmt.Print("Ingresa el ID que desea eliminar: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error leyendo la ID:", err)
		return
	}
	input = strings.TrimSpace(input)

	idEliminar, err := strconv.Atoi(input)

	if err != nil {
		fmt.Println("Error: Debe ingresar un ID valido.")
		return
	}

	index := -1

	for i, contacto := range *Contacts {
		if contacto.ID == idEliminar {
			index = i
			break
		}
	}

	if index != -1 {

		*Contacts = append((*Contacts)[:index], (*Contacts)[index+1:]...)
		fmt.Println("Contacto eliminado exitosamente")
	} else {
		fmt.Println("No se encontró ningún contacto con ese ID")

	}

}
