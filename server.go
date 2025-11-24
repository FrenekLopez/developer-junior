package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/freneklopez/developer-junior/contacts"
)

// Run configura y arranca el servidor Gin
func Run() {
	// Inicializamos datos de prueba.
	contacts.InitializeAgenda()

	router := gin.Default()

	//Rutas RESTful para la Agenda
	router.GET("/contacts", listContactsHandler)       // GET: Listar todos.
	router.POST("/contacts", createContactHandler)     // POST: Crea nuevo.
	router.GET("/contacts/:id", getContactByIDHandler) //GET: Obtener uno por ID.
	router.PUT("/contacts/:id", updateContactHandler)  //PUT: Actualizar por ID.
	router.DELETE("/contacts", deleteContactHandler)   //DELETE: Eliminar por ID.

	log.Println("Servidor corriendo en http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}

}

// Handlers (Controladre de ruta).
// listContactsHandler responde a GET /contacts devolviendo todos los contactos en JSON.
func listContactsHandler(c *gin.Context) {
	allContacts := contacts.GetAllContacts()
	c.JSON(http.StatusOK, allContacts) //Gin comvierte el slice en JSON.
}

// createContactHandler responde a POST /contacts, crea un nuevo contacto y devuelve un 201.
func createContactHandler(c *gin.Context) {
	var newContactData contacts.Contact

	// c.ShouldBindJSON mapea el JSON de la solicitud a la struct y valida campos requeridos.
	if err := c.ShouldBindJSON(&newContactData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON invalido. Asegurece de cumplir campos requeridos."})
		return
	}
	createdContact := contacts.AddContact(newContactData)
	c.JSON(http.StatusCreated, createdContact)
}

//getContactByIDHandler responde a GET /contacts/:id, devolviendo un solo contacto.

func getContactByIDHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID decontacto invalido. Debe de serr un numero."})
		return
	}

	contact, found := contacts.GetContactByID(id)

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "ID de contacto invalido. Debe de ser un numero"})
		return
	}

	c.JSON(http.StatusOK, contact)
}

// updateContactHandlerresponde a PUT /contacts/:id, actualizando un contacto existente.
func updateContactHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de contacto invalido. Debe de ser un numero."})
		return
	}

	var updatedData contacts.Contact
	if err := c.ShouldBindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON invalido"})
		return
	}

	contact, updateErr := contacts.UpdateContactByID(id, updatedData)

	if updateErr != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": updateErr.Error()})
		return
	}

	c.JSON(http.StatusOK, contact)

}

// deleteContactHandler responde a DELETE /contacts/:id, eliminando contacto.
func deleteContactHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Id de contacto invalido. Debe ser un numero."})
		return
	}

	deleteErr := contacts.DeleteContactByID(id)

	if deleteErr != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": deleteErr.Error()})
		return
	}

	//204 No Content para una eliminacion exitosa (es el estarndar REST)
	c.Status(http.StatusNoContent)

}

func main() {
	Run()
}
