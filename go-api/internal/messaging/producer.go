package messaging

import "github.com/IBM/sarama"

type Producer struct {
	client sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true

	client, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	return &Producer{client: client}, nil
}

func (p *Producer) Close() {
	_ = p.client.Close()
}

func (p *Producer) Publish(topic string, payload []byte) error {
	// TODO: define event schema and publish ingestion / processed events.
	_, _, err := p.client.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
	})
	return err
}
