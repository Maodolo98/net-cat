package tools

import (
	"bufio"
	"net"
)

type Users struct {
	Name   string
	cnx    net.Conn
	Reader *bufio.Reader
	Writer *bufio.Writer
}

type Message struct {
	period string
	sender string
	text   string
}
