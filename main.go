package main

import (
	start "netcat/server"
	c "netcat/tools"
	"os"
	
)

func main() {
	args := os.Args[1:]

	adresse := c.GetAddresse(args)
	start.StartServer(adresse)
}
