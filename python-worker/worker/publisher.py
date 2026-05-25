from kafka import KafkaProducer

from worker.config import Config


def build_producer(config: Config) -> KafkaProducer:
    return KafkaProducer(bootstrap_servers=config.kafka_brokers)


def publish_processed_event(producer: KafkaProducer, topic: str, payload: bytes) -> None:
    # TODO: define output event contract shared with the Go API.
    producer.send(topic, payload)
    producer.flush()

