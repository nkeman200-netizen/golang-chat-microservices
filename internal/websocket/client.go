package websocket

import (
	"chat-core/internal/service"
	jwtL "chat-core/pkg/jwt"
	"chat-core/pkg/response"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

const(
	// batas waktu sebelum kita anggap disconnect
	pongWait = time.Second * 60
	// lama waktu mengirim status connect 
	pingPeriod = (pongWait * 9) / 10 // 60-6=54
	maxMessageSize = 512
)

type MessagePayload struct{
	UserID uint64 `json:"user_id"`
	ConversationID uint64 `json:"conversation_id"`
	Text string `json:"text"`
}

var upgrade=websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub  *Hub
	send chan *MessagePayload
	conn *websocket.Conn
	user uint64
	msgService service.MessageService
	convServise service.ConversationService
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
			if websocket.IsUnexpectedCloseError(err,websocket.CloseGoingAway,websocket.CloseAbnormalClosure,websocket.CloseNormalClosure){
				slog.Error("Error read message", "user_id", c.user, "error", err)
			}
			break
		}
		var payload MessagePayload
		err=json.Unmarshal(msg,&payload)
		if err != nil {
			slog.Error("Fungsi unmarshal gagal", "user_id", c.user, "error", err)
			continue
		}
		payload.UserID=c.user

		ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
		defer cancel()
		if exist:=c.convServise.GetExistByUserID(ctx,payload.ConversationID,payload.UserID); !exist {
			slog.Warn("Unauthorization access attempt", "user_id", payload.UserID, "target_conversation_id", payload.ConversationID)
			break
		}
		err=c.msgService.CreateMessageTx(ctx,payload.ConversationID,payload.UserID,payload.Text)
		if err != nil {
			c.conn.WriteMessage(websocket.CloseInternalServerErr,nil)
			slog.Error("Gagal menyimpan pesan ke database", "user_id", payload.UserID, "conversation_id", payload.ConversationID, "error", err)
			return 
		}
		c.hub.broadcast<-&payload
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
		case payload,ok:=<-c.send: //send pesan
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage,[]byte{})
				return 
			}
			msgPayload,_:=json.Marshal(payload)
			err:=c.conn.WriteMessage(websocket.TextMessage,msgPayload)
			if err != nil {
				return 
			}
		case <-ticker.C://ping pong heartBeat
			c.conn.SetWriteDeadline(time.Now().Add(pingPeriod))
			err:=c.conn.WriteMessage(websocket.PingMessage,nil)
			if err != nil {
				return 
			}
		}
	}
}

func ServeWS(convServise service.ConversationService,msg service.MessageService,hub *Hub,w http.ResponseWriter, r *http.Request){
	tokenStr:=r.URL.Query().Get("token")
	claims:=&jwtL.UserClaim{}
	token,err:=jwt.ParseWithClaims(tokenStr,claims,func(t *jwt.Token) (any, error) {
		if _,ok:=t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil,http.ErrAbortHandler
		}
		return []byte(os.Getenv("SECRET_KEY")),nil
	})
	
	if err!=nil || !token.Valid{
		response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
		return 
	}

	conn,err:=upgrade.Upgrade(w,r,nil)
	if err != nil {
		slog.Error("Gagal upgrade ke websocket", "error", err)
		return
	}
	client:=&Client{
		hub: hub,
		conn: conn,
		send: make(chan *MessagePayload,256),
		user: claims.UserID,
		msgService: msg,
		convServise: convServise,
	}
	hub.register <- client

	go client.WritePump()
	go client.ReadPump()
}