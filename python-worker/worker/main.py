import json
import logging
import signal
from types import FrameType

from worker.config import load_config
from worker.consumer import build_consumer
from worker.processor import process_document
from worker.publisher import build_producer, publish_processed_event


logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")


shutdown_requested = False


def request_shutdown(signum: int, _frame: FrameType | None) -> None:
    global shutdown_requested
    shutdown_requested = True
    logging.info("shutdown requested signal=%s", signum)


def message_context(message: object) -> dict[str, int | None]:
    return {
        "partition": getattr(message, "partition", None),
        "offset": getattr(message, "offset", None),
    }


def main() -> None:
    signal.signal(signal.SIGINT, request_shutdown)
    signal.signal(signal.SIGTERM, request_shutdown)

    config = load_config()
    consumer = build_consumer(config)
    producer = build_producer(config)

    logging.info("worker started topic=%s", config.kafka_input_topic)

    try:
        while not shutdown_requested:
            message_batch = consumer.poll(timeout_ms=1000)
            if not message_batch:
                continue

            if shutdown_requested:
                logging.info("shutdown requested before processing polled batch")
                break

            for _topic_partition, messages in message_batch.items():
                for message in messages:
                    context = message_context(message)
                    logging.info(
                        "processing message partition=%s offset=%s",
                        context["partition"],
                        context["offset"],
                    )

                    result = process_document(
                        {
                            "key": message.key,
                            "value": message.value,
                            "partition": message.partition,
                            "offset": message.offset,
                        }
                    )

                    publish_processed_event(
                        producer,
                        config.kafka_output_topic,
                        json.dumps(result).encode("utf-8"),
                    )

                    logging.info(
                        "published processed message partition=%s offset=%s",
                        context["partition"],
                        context["offset"],
                    )

                if shutdown_requested:
                    logging.info(
                        "shutdown requested: drained current partition batch partition=%s",
                        getattr(_topic_partition, "partition", None),
                    )

            if shutdown_requested:
                logging.info("shutdown requested: current poll batch drained")
                break
    finally:
        logging.info("worker shutting down")
        consumer.close()
        producer.close()
        logging.info("worker stopped")


if __name__ == "__main__":
    main()
