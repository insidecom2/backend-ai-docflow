from dataclasses import dataclass
import os


@dataclass
class Config:
    kafka_brokers: list[str]
    kafka_input_topic: str
    kafka_output_topic: str
    kafka_consumer_group: str
    database_url: str


def load_config() -> Config:
    return Config(
        kafka_brokers=[os.getenv("KAFKA_BROKERS", "redpanda:9092")],
        kafka_input_topic=os.getenv("KAFKA_INPUT_TOPIC", "documents.ingest"),
        kafka_output_topic=os.getenv("KAFKA_OUTPUT_TOPIC", "documents.processed"),
        kafka_consumer_group=os.getenv("KAFKA_CONSUMER_GROUP", "docflow-worker"),
        database_url=os.getenv(
            "DATABASE_URL",
            "postgres://docflow:docflow@postgres:5432/docflow?sslmode=disable",
        ),
    )

