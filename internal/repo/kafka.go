package repo

import (
	"service-study-progress/lib/kafka"
	"sync"
)

var (
	kafkaProducer     *kafka.Producer
	kafkaProducerOnce sync.Once
)

// GetKafkaProducer trả về producer dùng chung, tái sử dụng toàn hệ thống
func GetKafkaProducer() *kafka.Producer {
	kafkaProducerOnce.Do(func() {
		cfg := kafka.KafkaConfig
		// Truyền đủ danh sách brokers và clientID
		kafkaProducer = kafka.NewProducer(cfg.Brokers, cfg.ClientID)
	})
	return kafkaProducer
}
