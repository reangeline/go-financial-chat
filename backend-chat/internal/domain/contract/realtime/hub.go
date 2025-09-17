package contract_realtime

// Conn é uma interface mínima para abstrair a conexão WS (ou similar).
// Mantém o transporte desacoplado da implementação (gorilla, nhooyr, etc).
type Conn interface {
	Write([]byte) error
	Close() error
}

// Hub define as operações básicas de tempo real por sala.
type Hub interface {
	// Join registra a conexão do usuário na room.
	Join(roomID, userID string, conn Conn) error

	// Leave remove a conexão do usuário da room.
	Leave(roomID, userID string)

	// Publish envia payload para todos os conectados na room.
	// Implementações podem optar por ignorar se não houver assinantes.
	Publish(roomID string, payload []byte) error
}
