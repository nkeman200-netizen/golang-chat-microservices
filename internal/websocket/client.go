package websocket

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const(
	// batas waktu sebelum kita anggap disconnect
	pongWait = time.Second * 60
	// lama waktu mengirim status connect 
	pingPeriod = (pongWait * 9) / 10 // 60-6=54
	maxMessageSize = 512
)

var upgrade=websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub  *Hub
	send chan []byte
	conn *websocket.Conn
	user uint64
}

func(c *Client) ReadPump(){
	defer func ()  {
		c.hub.unregister<-c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(appData string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for{
		_,msg,err:=c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,websocket.CloseGoingAway,websocket.CloseAbnormalClosure){
				log.Printf("error: %v",err)
			}
			break
		}
		c.hub.broadcast<-msg
	}
}

func(c *Client) WritePump(){
	ticker:=time.NewTicker(pingPeriod)
	defer func ()  {
		c.conn.Close()	
		ticker.Stop()
	}()

	
	for{
		select {
		case msg,ok:=<-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage,[]byte{})
				return 
			}
			err:=c.conn.WriteMessage(websocket.TextMessage,msg)
			if err != nil {
				return 
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(pingPeriod))
			err:=c.conn.WriteMessage(websocket.PingMessage,nil)
			if err != nil {
				return 
			}
		}
	}
}

func ServeWS(hub *Hub,w http.ResponseWriter, r *http.Request){
	conn,err:=upgrade.Upgrade(w,r,nil)
	if err != nil {
		log.Println("Gagal upgrade ke websocket: "+err.Error())
		return 
	}
	client:=&Client{
		hub: hub,
		conn: conn,
		send: make(chan []byte,256),
		user: 1,	
	}
	hub.register <- client

	go client.WritePump()
	go client.ReadPump()
}