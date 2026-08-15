package websocket

import (
	"chat-core/internal/service"
	"context"
	"log"
	"time"
)

type Hub struct {
	broadcast  chan *MessagePayload
	register   chan *Client
	unregister chan *Client
	clients    map[*Client]bool
	convs       service.ConversationService
}

func NewHub(convs service.ConversationService) *Hub {
	return &Hub{
		broadcast:  make(chan *MessagePayload),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    map[*Client]bool{},
		convs: convs,
	}
}

func (h *Hub) Run() {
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
			ids,err:=h.convs.GetParticipantsByConversationID(ctx,payload.ConversationID)
			if err != nil {
				log.Println("Gagal memuat peserta: ", err)
				cancel()
				continue
			}
			participantsMap:=make(map[uint64]bool)
			for _,p := range ids{
				participantsMap[p.UserID]=true
			}
			
			for client := range h.clients{
				_,ditemukan:=participantsMap[client.user] //pencarian dalam map
				if ditemukan { //tidak ditemukan
					client.send<-payload
				}
			}
			cancel()
		}
	}
}