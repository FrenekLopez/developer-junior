package contacts

import (
	"errors"
)

// Contact - Las etiquetas `json:"..."` son cruciales para que Gin mapee JSON.
type Contact struct {
	ID       int    `json:"id"`
	Name     string `json:"name" binding:"required"` // 'binding:"required"' es una validación de Gin
	LastName string `json:"lastName"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

// Contacts es el slice que almacena la agenda (almacenamiento en memoria).
var Contacts []Contact
var NextID int = 1

// --- Funciones CRUD adaptadas para APIs ---

// InitializeAgenda sets up the agenda with sample data.
func InitializeAgenda() {
	Contacts = append(Contacts, Contact{ID: NextID, Name: "Alice", LastName: "Smith", Phone: "555-1234", Email: "alice@ejemplo.com"})
	NextID++
	Contacts = append(Contacts, Contact{ID: NextID, Name: "Bob", LastName: "Johnson", Phone: "555-5678", Email: "bob@ejemplo.com"})
	NextID++
}

// AddContact agrega un nuevo contacto (recibe datos y devuelve el objeto creado).
func AddContact(newContactData Contact) Contact {
	newContactData.ID = NextID
	Contacts = append(Contacts, newContactData)
	NextID++
	return newContactData
}

// GetAllContacts devuelve el slice completo de contactos (para GET /contacts).
func GetAllContacts() []Contact {
	return Contacts
}

// GetContactByID busca un contacto por ID.
func GetContactByID(id int) (Contact, bool) {
	for _, contact := range Contacts {
		if contact.ID == id {
			return contact, true
		}
	}
	return Contact{}, false
}

// UpdateContactByID actualiza un contacto por ID y devuelve el contacto actualizado o un error.
func UpdateContactByID(id int, updatedData Contact) (Contact, error) {
	for i := range Contacts {
		if Contacts[i].ID == id {
			// Actualizamos solo si el campo viene en la solicitud JSON
			if updatedData.Name != "" {
				Contacts[i].Name = updatedData.Name
			}
			if updatedData.LastName != "" {
				Contacts[i].LastName = updatedData.LastName
			}
			if updatedData.Phone != "" {
				Contacts[i].Phone = updatedData.Phone
			}
			if updatedData.Email != "" {
				Contacts[i].Email = updatedData.Email
			}
			return Contacts[i], nil
		}
	}
	return Contact{}, errors.New("contact not found")
}

// DeleteContactByID elimina un contacto por ID y devuelve un error si no lo encuentra.
func DeleteContactByID(id int) error {
	for i, contact := range Contacts {
		if contact.ID == id {
			Contacts = append(Contacts[:i], Contacts[i+1:]...)
			return nil // Éxito en la eliminación
		}
	}
	return errors.New("contact not found")
}
