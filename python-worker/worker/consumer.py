from kafka import KafkaConsumer

from worker.config import Config


def build_consumer(config: Config) -> KafkaConsumer:
    return KafkaConsumer(
        config.kafka_input_topic,
        bootstrap_servers=config.kafka_brokers,
        group_id=config.kafka_consumer_group,
        auto_offset_reset="earliest",
        enable_auto_commit=True,
    )

