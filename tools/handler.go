package tools

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

var (
	clients       = make(map[string]Users) // Map pour stocker les connexions des clients
	clientsMu     sync.Mutex               // Mutex pour protéger l'accès à la map des clients
	incoming      = make(chan Message)     // Channel pour les messages entrants
	activeClients = 0                      // Compteur de clients actifs
	maxClients    = 10
	chatLog       *log.Logger // Nombre maximal de clients autorisés
	messageBuffer strings.Builder
)

func ClientHandler(conn net.Conn) {
	defer conn.Close()

	if activeClients >= maxClients {
		fmt.Fprintln(conn, "Désolé, le serveur est plein. Réessayez plus tard.")
		return
	}
	fmt.Fprintln(conn, "Welcome to TCP-Chat!")
	PrintLogo(conn)
	var name string = ""
	var err error
	//fmt.Fprint(conn, "[ENTER YOUR NAME]:")
	// name, err = bufio.NewReader(conn).ReadString('\n')
	// name=strings.TrimSpace(name)
	//

	for name == "\n" || name == "" {
		fmt.Fprint(conn, "[ENTER A valid  NAME]:")
		name, err = bufio.NewReader(conn).ReadString('\n')
		name = name[:len(name)-1]
		name = strings.TrimSpace(name)
	}
	if err != nil {
		fmt.Println("Erreur lors de la lecture du nom d'utilisateur:", err)
		return
	}

	//entete:=fmt.Sprint("[%s][%s]",time.Now().Format("2006-01-02 15:04:05"),name)
	client := Users{
		Name:   name,
		cnx:    conn,
		Reader: bufio.NewReader(conn),
		Writer: bufio.NewWriter(conn),
	}

	defer Deconnexion(&client)

	clientsMu.Lock()
	clients[name] = client
	activeClients++
	if activeClients > 1 {
		nwHostInform(&client, "has joined our chat...")
	}
	clientsMu.Unlock()
	fmt.Println(clients)
	sendPreviousMessages(&client)
	prefixe := fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.Name)

	for {
		// Lire le message du client
		fmt.Fprint(conn, prefixe)

		message, err := client.Reader.ReadString('\n')
		text:=strings.TrimSpace(message)

		if err != nil {

			break
		}

		// Traiter le message reçu
		if message != "\n" && text!=""{
			go broadcastMessage(&client, message)

		}

	}

}
