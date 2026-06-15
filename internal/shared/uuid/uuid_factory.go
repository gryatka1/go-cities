package uuid

import "github.com/google/uuid"

type UuidFactory struct{}

func NewUuidFactory() *UuidFactory {
	return &UuidFactory{}
}

func (uf *UuidFactory) NewUuid() uuid.UUID {
	return uuid.New()
}
