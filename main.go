package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

// Estructura de datos del formulario
type FormData struct {
	Nombre   string
	Edad     string
	Telefono string
}

// Estructura de datos para el payload de la API de Omada
type AuthPayload struct {
	Auth bool `json:"auth"`
}

// Conexión a SQLite y creación de tabla si no existe
func connectSQLite() *sql.DB {
	db, err := sql.Open("sqlite", "personaldeit.db")
	if err != nil {
		log.Fatalf("❌ No se pudo conectar a SQLite: %v", err)
	}

	createTable := `CREATE TABLE IF NOT EXISTS usuarios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT,
		edad TEXT,
		telefono TEXT
	);`

	if _, err := db.Exec(createTable); err != nil {
		log.Fatalf("❌ No se pudo crear la tabla: %v", err)
	}

	fmt.Println("✅ Conectado a SQLite")
	return db
}

func main() {
	db := connectSQLite()
	defer db.Close()

	http.HandleFunc("/", formHandler)
	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		submitHandler(w, r, db)
	})

	fmt.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Formulario para que los usuarios ingresen sus datos
func formHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "No se pudo cargar la plantilla HTML", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// Guardar los datos ingresados en SQLite, autenticar Omada y redirigir a Instagram
func submitHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// 1. Recibir los datos del formulario
	form := FormData{
		Nombre:   r.FormValue("nombre"),
		Edad:     r.FormValue("edad"),
		Telefono: r.FormValue("telefono"),
	}

	token := r.FormValue("token")
	clientMac := r.FormValue("clientMac")
	apMac := r.FormValue("apMac")
	ssid := r.FormValue("ssid")

	// 2. Guardar los datos en la base de datos
	stmt := `INSERT INTO usuarios(nombre, edad, telefono) VALUES (?, ?, ?)`
	_, err := db.Exec(stmt, form.Nombre, form.Edad, form.Telefono)
	if err != nil {
		http.Error(w, "Error guardando en la base de datos", http.StatusInternalServerError)
		return
	}

	// 3. Realizar la autenticación en Omada si hay datos
	if token != "" && clientMac != "" && apMac != "" && ssid != "" {
		url := fmt.Sprintf("http://192.168.1.35:8088/portal/auth?clientMac=%s&apMac=%s&ssid=%s&token=%s", clientMac, apMac, ssid, token)
		payload := AuthPayload{Auth: true}
		jsonPayload, _ := json.Marshal(payload)

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
		if err != nil {
			log.Println("Error al crear la petición a Omada:", err)
		} else {
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Println("Error al autorizar en Omada:", err)
			} else {
				defer resp.Body.Close()
				omadaResponse, _ := ioutil.ReadAll(resp.Body)
				log.Println("Respuesta Omada:", string(omadaResponse))
			}
		}
	}

	// 4. Mostrar mensaje y redirigir a Instagram después de 3 segundos
	redirectHTML := `
	<!DOCTYPE html>
	<html lang="es">
	<head>
		<meta charset="UTF-8">
		<meta http-equiv="refresh" content="3;url=https://www.instagram.com/">
		<title>Redirigiendo...</title>
		<style>
			  body {
            font-family: 'Montserrat', sans-serif;
            margin: 0;
            padding: 0;
            background-image: 
        repeating-linear-gradient(245deg, rgb(0,0,0) 0px, rgb(0,0,0) 30px, transparent 30px, transparent 35px),
        repeating-linear-gradient(164deg, rgb(0,0,0) 0px, rgb(0,0,0) 30px, transparent 30px, transparent 35px),
        repeating-linear-gradient(367deg, rgb(0,0,0) 0px, rgb(0,0,0) 30px, transparent 30px, transparent 35px),
        linear-gradient(119deg, rgb(247,232,77), rgba(195,9,9,0));
            color: #fff; /* Texto blanco por defecto */
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            position: relative;
            overflow: hidden; /* Oculta el exceso de las formas */
        }
			h2 { color: #fffb00ff; }
		</style>
	</head>
	<body>
		<h2>✅ Gracias, estás siendo redirigido a Instagram...</h2>
		<p>Si no se redirige automáticamente, <a href="https://www.instagram.com/">haz clic aquí</a>.</p>
	</body>
	</html>
	`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(redirectHTML))
}