package server

import (
	"fmt"
	"net"
	c "netcat/tools"
)

func StartServer(adresse string) {
	listener, error := net.Listen("tcp", adresse)
	if error != nil {
		fmt.Println(adresse)
		fmt.Println("erreur adresse non valide")
		return
	}
	defer listener.Close()

	fmt.Println("Server start...")
	fmt.Println("on...", adresse)

	for {
		con, error := listener.Accept()
		if error != nil {
			fmt.Println("Erreur lors de la connexion:", error)
			continue
		}
		go c.ClientHandler(con)
	}
}
