package websocket

import (
	"chat-core/internal/entity"
	"chat-core/internal/service"
	"chat-core/pkg/envenlop"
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
	go h.ListenConversationPubSub()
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
		}
	}
}


func (h *Hub) ListenPubSub(){
	c:=context.Background()
	pubSub:=h.redisClient.Subscribe(c,"chat_channel")
	for msg := range pubSub.Channel(){ 
		var envenlope envenlop.EnvelopePattern[json.RawMessage]
		if err:=json.Unmarshal([]byte(msg.Payload),&envenlope);err!=nil{
			slog.Error("Eror pada unmarshal listenPubSub ","envenlope_raw",msg.Payload,"error",err.Error())
			continue
		}
		key:=fmt.Sprintf("conversation:%d:participants",envenlope.ConversationID)
		
		exist:=h.redisClient.Exists(c,key).Val() //cek apakah key sudah ada di cache blm
		if exist==0 { // kalo blm, tambahin
			cx,cancel:=context.WithTimeout(c,3*time.Second)
			prts,err:=h.convs.GetParticipantsByConversationID(cx,envenlope.ConversationID)
			if err != nil {
				slog.Error("Error convService ListenPubSub", "conversation_id", envenlope.ConversationID, "error", err)
				cancel()
				continue
			}
			for _,pID := range prts{
				h.redisClient.SAdd(c,key,pID.UserID) //SET
			}
			h.redisClient.Expire(c,key,24*time.Hour)
			cancel()
		}
		//seleksi
		switch envenlope.Type {
			case "new_message":
				prtIDStr,err:=h.redisClient.SMembers(c,key).Result() // GET
				if err != nil {
					slog.Error("Error pada SMembers listenPubSub", "key", key, "error", err)
					continue
				}
				
				participantsMap:=make(map[uint64]bool)
				for _,id := range prtIDStr{
					idUint,_:=strconv.ParseUint(id,10,64)
					participantsMap[idUint]=true
				}
				
				data,err:=envenlop.UnmarshalGeneric[entity.MessageCreatedEvent](envenlope.Data)
				if err != nil {
					slog.Error("Hub conversation: Gagal Mengambil data new conversation")
					return 
				}
				payload:=MessagePayload{
					UserID:data.SenderID,
					ConversationID:envenlope.ConversationID,
					Text:data.Body,
				}
				for client := range h.clients{
					_,ditemukan:=participantsMap[client.user] //pencarian dalam map
					if ditemukan { //ditemukan
						client.send<-&payload
					}
				}
			case "error_message": //giaman error handling nya si
				data,err:=envenlop.UnmarshalGeneric[envenlop.ErrEnvenlopData](envenlope.Data)
				if err != nil {
					slog.Error("Hub conversation: Gagal Mengambil data new conversation")
					return 
				}
				payload:=MessagePayload{
					UserID:data.UserID,
					ConversationID:envenlope.ConversationID,
					Text:data.Message,
				}
				for client := range h.clients{
					if client.user==data.UserID { //ditemukan
						client.send<-&payload //harusnya kita bikin payload send yang bisa mengidentifikasi suscces error kan? 
					}
				}
		}
	}
}

func(h *Hub) ListenConversationPubSub(){
	pubSub:=h.redisClient.Subscribe(context.Background(),"conversation_channel")
	
	for msg := range pubSub.Channel(){
		var envenlopeRaw envenlop.EnvelopePattern[json.RawMessage]
		err:=json.Unmarshal([]byte(msg.Payload),&envenlopeRaw)
		if err != nil {
			slog.Error("Error pada unmarshal conversation pub sub","envenlop_raw",msg.Channel,"error",err)
			continue
		}
		switch envenlopeRaw.Type {
			case "new_conversation":
				data,err:=envenlop.UnmarshalGeneric[*entity.ConversationCreatedEvent](envenlopeRaw.Data)
				if err != nil {
					slog.Error("Hub conversation: Gagal Mengambil data new conversation")
					return 
				}
				payload:=MessagePayload{
					ConversationID: envenlopeRaw.ConversationID,
					UserID: data.IDs[len(data.IDs)-1], // user id pemilik request, slalu dibelakang
					Text:msg.Payload,
				}
				participants:=make(map[uint64]bool)
				for _,id := range data.IDs{
					participants[id]=true
				}
				for client := range h.clients{
					_,exis:=participants[client.user] // bool pertama sebagai value, kedua sebagai idiom
					if exis {
						client.send <- &payload
					}
				}
			case "error_conversation":
				data,err:=envenlop.UnmarshalGeneric[envenlop.ErrEnvenlopData](envenlopeRaw.Data)
				if err != nil {
					slog.Error("Hub conversation: Gagal Mengambil data new conversation")
					return 
				}
				payload:=MessagePayload{
					ConversationID: 0,
					UserID: data.UserID,
					Text: msg.Payload,
				}
				for client := range h.clients{
					if client.user==data.UserID {
						client.send <- &payload
					}
				}
		}
	}
}