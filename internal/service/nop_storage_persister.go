package service

import "context"

type NopPersister struct{}

func NewNopPersister() *NopPersister {
	return &NopPersister{}
}

func (persister *NopPersister) Init(ctx context.Context) error {
	return nil
}

func (persister *NopPersister) Flush(ctx context.Context) error {
	return nil
}
