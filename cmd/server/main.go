package main

import (
	"fmt"
	"service-study-progress/app"
	"service-study-progress/internal/consts"
	"service-study-progress/internal/producer"
	"service-study-progress/internal/repo"
	"service-study-progress/lib/kafka"
	"service-study-progress/router"
)

func main() {
	fmt.Println("*************** SERVER MODE ***************")
	app.Setup()
	fmt.Println("*************** SETUP KAFKA ***************")
	kafka.Setup()
	// Tạo topic cho study progress
	if err := kafka.CreateTopic(consts.KAFKA_TOPIC_PROGRESS_STUDY, 3, 2); err != nil {
		fmt.Printf("Failed to create study progress topic: %v\n", err)
	}

	// Khởi động study progress producer
	if err := producer.StartGlobalProducer(); err != nil {
		fmt.Printf("Failed to start study progress producer: %v\n", err)
	} else {
		fmt.Println("Study progress producer started successfully")
	}

	kafkaProducer := repo.GetKafkaProducer()
	defer func() {
		kafkaProducer.Close()
		producer.StopGlobalProducer() // Cleanup khi shutdown
	}()
	router.Setup()
}
