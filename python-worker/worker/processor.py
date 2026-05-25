from collections.abc import Mapping


def process_document(event: Mapping[bytes, bytes] | dict) -> dict:
    # TODO: parse event payload, extract PDF content, build embeddings, and run RAG steps.
    return {
        "status": "processed",
        "detail": "business logic not implemented",
        "source": str(event),
    }

