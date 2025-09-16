package db

import "lora-test-messages/helpers"

type LocalDb struct {
	ChatChannels map[string][]helpers.LoraRequestMessage
}

func NewLocalDb() *LocalDb {
	return &LocalDb{
		ChatChannels: make(map[string][]helpers.LoraRequestMessage),
	}
}

func (ldb *LocalDb) Push(uuid string, msg helpers.LoraRequestMessage) error {

	// v, ok := ldb.ChatChannels[uuid]
	// if !ok {
		// ldb.ChatChannels[uuid] = append(ldb.ChatChannels[uuid], msg)
	// }

	ldb.ChatChannels[uuid] = append(ldb.ChatChannels[uuid], msg)
	return nil
}