package server

import (
	"io"
	"log"
	"net"
	"strconv"

	"github.com/Prashantbhati7/TCP-echo-server/config"
)

func readcommand(c net.Conn)(string,error){
	var buf []byte = make([]byte,512)
	n,err := c.Read(buf)	// blocking call: return only when data received or error/disconnection
	if err!= nil{
		return "",err
	}
	return string(buf[:n]),nil
}

func respond(cmd string, c net.Conn) error{
	if _,err := c.Write([]byte(cmd));err!=nil{
		return err
	}
	return nil
}


func RunSyncTCPServer() {
	log.Println("starting a synchronous TCP server on ",config.Host,config.Port)
	var con_client int = 0
	// blocking call: waiting for new client to connect 
	lsnr , err := net.Listen("tcp",config.Host+":"+strconv.Itoa(config.Port))
	if err!= nil{
		panic(err)
	}
	for{
		c,err:=lsnr.Accept()
		if err!= nil{
			panic(err)
		}
		con_client++
		log.Println("client connected with remote address ",c.RemoteAddr()," concurrent client ",con_client)
		
		for{
			cmd,err := readcommand(c);
			if err != nil {
				c.Close()
				con_client -= 1
				log.Println("client disconnected", c.RemoteAddr(), " concurrent client ", con_client)
				if err != io.EOF {
					log.Println("err ", err)
				}
				break
			}
			log.Println("command ", cmd)
			if err = respond(cmd, c); err != nil {
				c.Close()
				con_client -= 1
				log.Println("client disconnected", c.RemoteAddr(), " concurrent client ", con_client)
				if err != io.EOF {
					log.Println("err ", err)
				}
				break
			}
		}


	}
}