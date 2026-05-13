package main

import "sync"

type NotificationManager struct {
	clients map[string]map[chan string]bool
	mu      sync.RWMutex
}

func NewNotificationManager() *NotificationManager {
	return &NotificationManager{
		clients: make(map[string]map[chan string]bool),
	}
}

// Registruje novi channel. Stvara mapu ako je ovo prvi klijent za taj ključ.
func (n *NotificationManager) AddClient(key string, client chan string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.clients[key] == nil {
		n.clients[key] = make(map[chan string]bool)
	}

	n.clients[key][client] = true
}

// Uklanja channel iz mape i zatvara ga. Ovo uzrokuje da streamSSE vrati false i time završi HTTP response.
func (n *NotificationManager) RemoveClient(key string, client chan string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if clients := n.clients[key]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(n.clients, key)
		}
	}

	close(client)
}

// Šalje poruku svim channels pod zadanim ključem. Spori ili popunjeni se preskaču, umjesto da se blokira cijeli sistem.
func (n *NotificationManager) Notify(key, message string) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	for client := range n.clients[key] {
		select {
		case client <- message:
		default:
		}
	}
}
