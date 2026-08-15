package websocket

import (
	"chat-core/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Hub struct {
	broadcast  chan *MessagePayload
	register   chan *Client
	unregister chan *Client
	clients    map[*Client]bool
	convs       service.ConversationService
	redisClient *redis.Client
}

func NewHub(convs service.ConversationService,redisClient *redis.Client) *Hub {
	return &Hub{
		broadcast:  make(chan *MessagePayload),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    map[*Client]bool{},
		convs: convs,
		redisClient: redisClient,
	}
}

func (h *Hub) Run() {
	go h.ListenPubSub()
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			_, bool := h.clients[client]
			if bool {
				delete(h.clients, client)
				close(client.send)
			}
		case payload := <-h.broadcast:
			ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
			pub,err:=json.Marshal(payload)
			if err != nil {
				slog.Error("Eror pada json marshal publish","conversation_id",payload.ConversationID,"error",err)
				cancel()
				continue 
			}
			
			h.redisClient.Publish(ctx,"chat_channel",pub)
			cancel()
		}
	}
}


func (h *Hub) ListenPubSub(){
	c:=context.Background()
	pubSub:=h.redisClient.Subscribe(c,"chat_channel")
	for msg := range pubSub.Channel(){ 
		var payload MessagePayload
		data:=[]byte(msg.Payload)
		if err:=json.Unmarshal(data,&payload);err!=nil{
			slog.Error("Eror pada unmarshal listenPubSub ","payload_raw",msg.Payload,"error",err.Error())
			continue
		}
		key:=fmt.Sprintf("conversation:%d:participants",payload.ConversationID)

		exist:=h.redisClient.Exists(c,key).Val() //cek apakah key sudah ada di cache blm
		if exist==0 { // kalo blm, tambahin
			cx,cancel:=context.WithTimeout(c,3*time.Second)
			prts,err:=h.convs.GetParticipantsByConversationID(cx,payload.ConversationID)
			if err != nil {
				slog.Error("Error convService ListenPubSub", "conversation_id", payload.ConversationID, "error", err)
				cancel()
				continue
			}
			for _,pID := range prts{
				h.redisClient.SAdd(c,key,pID.UserID)
			}
			h.redisClient.Expire(c,key,24*time.Hour)
			cancel()
		}
		
		prtIDStr,err:=h.redisClient.SMembers(c,key).Result() // kalo ada, langsung pake
		if err != nil {
			slog.Error("Error pada SMembers listenPubSub", "key", key, "error", err)
			continue
		}

		participantsMap:=make(map[uint64]bool)
		for _,id := range prtIDStr{
			idUint,_:=strconv.ParseUint(id,10,64)
			participantsMap[idUint]=true
		}
		
		for client := range h.clients{
			_,ditemukan:=participantsMap[client.user] //pencarian dalam map
			if ditemukan { //ditemukan
				client.send<-&payload
			}
		}
	}
}