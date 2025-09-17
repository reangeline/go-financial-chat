package contract_idem

import "time"

// Store para prevenir processamento duplicado do mesmo comando.
// Ex.: chave = OriginalMessageID (ou JobID).
type Store interface {
	// Reserve tenta reservar a chave por um TTL.
	// Retorna (true, nil) se a reserva foi criada agora (pode processar),
	// (false, nil) se já existia (não processe),
	// ou (false, err) em erro de backend.
	Reserve(key string, ttl time.Duration) (bool, error)

	// Done (opcional) para marcar conclusão permanente (se o backend exigir).
	// Implementações podem no-op.
	Done(key string) error
}
