package tools

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

func broadcastMessage(sender *Users, message string) {
	// Envoyer le message à tous les clients sauf à l'expéditeur
	if message == "" {
		return
	}
	err3 := InitLog()
	if err3 != nil {
		fmt.Println("erreur lors de la creation du fichier log")
		return

	}
	chatLog.SetFlags(0)
	chatLog.Printf("[%s][%s]: %s\n", time.Now().Format("2006-01-02 15:04:05"), sender.Name, message)
	for _, client := range clients {
		if client.Name != sender.Name {
			client.Writer.WriteString("\n" + fmt.Sprintf("[%s][%s]: %s", time.Now().Format("2006-01-02 15:04:05"), sender.Name, message))
			client.Writer.WriteString(fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.Name))

			client.Writer.Flush()
		}
	}
}

func nwHostInform(sender *Users, info string) {
	message := sender.Name + " " + info
	for _, client := range clients {
		if client.Name != sender.Name {
			client.Writer.WriteString("\n" + fmt.Sprintf(message) + "\n")
			client.Writer.WriteString(fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.Name))

			client.Writer.Flush()
		}
	}
}

func Deconnexion(client *Users) {

	clientsMu.Lock()
	delete(clients, client.Name)
	clientsMu.Unlock()
	activeClients--

	nwHostInform(client, "has left our chat...")
	client.cnx.Close()
}

func GetAddresse(args []string) string {
	if len(args) > 1 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		os.Exit(0)
	}
	if len(args) == 0 {
		port := ":8989"
		return port
	}
	port := ":" + args[0]
	return port
}

func PrintLogo(conn net.Conn) {
	file, err := os.Open("files/logo.txt")
	if err != nil {
		fmt.Println("lors de la lecture du logo")
		return
	}
	defer file.Close()

	fmt.Println(conn, "server en cours d'exécution...")

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintln(conn, line)
	}

}

func InitLog() error {
	file, err := os.OpenFile("files/eng.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Impossible d'ouvrir le fichier de log : %s", err)
		return err
	}

	chatLog = log.New(io.MultiWriter(file, &messageBuffer), "", log.Ldate|log.Ltime)
	return nil
}

func sendPreviousMessages(client *Users) {
	previousMessages := messageBuffer.String()
	client.Writer.WriteString(previousMessages)
	client.Writer.Flush()
}
