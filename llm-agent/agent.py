import asyncio
import json
import os
import logging

import httpx
import nats
from opentelemetry import trace
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("llm-agent")

NATS_URL = os.getenv("NATS_URL", "nats://localhost:4222")
OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://localhost:11434")
TASK_TYPE = "explain_recommendations"


def setup_tracing():
    endpoint = os.getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")
    if not endpoint.endswith("/v1/traces"):
        endpoint = endpoint.rstrip("/") + "/v1/traces"
    provider = TracerProvider(resource=Resource.create({"service.name": "llm-agent"}))
    provider.add_span_processor(
        BatchSpanProcessor(OTLPSpanExporter(endpoint=endpoint))
    )
    trace.set_tracer_provider(provider)
    return trace.get_tracer("llm-agent")


async def generate_explanation(payload: dict) -> str:
    user_id = payload.get("user_id", "unknown")
    items = payload.get("scored_items") or payload.get("recommendations") or []
    titles = [i.get("title", i.get("item_id", "?")) for i in items[:5]]
    prompt = (
        f"Пользователь {user_id} получил рекомендации: {', '.join(titles)}. "
        "Кратко объясни на русском, почему эти товары подходят (2-3 предложения)."
    )

    try:
        async with httpx.AsyncClient(timeout=30.0) as client:
            resp = await client.post(
                f"{OLLAMA_HOST}/api/generate",
                json={"model": "llama3.2", "prompt": prompt, "stream": False},
            )
            if resp.status_code == 200:
                data = resp.json()
                return data.get("response", "").strip()
    except Exception as e:
        logger.warning("Ollama unavailable: %s", e)

    return (
        f"Рекомендации для {user_id} основаны на схожести с другими пользователями "
        f"и истории просмотров. Топ позиции: {', '.join(titles)}."
    )


async def main():
    tracer = setup_tracing()
    nc = await nats.connect(NATS_URL)

    async def handler(msg):
        task = json.loads(msg.data.decode())
        with tracer.start_as_current_span("llm.explain") as span:
            span.set_attribute("task.id", task["id"])
            try:
                payload = json.loads(task["payload"])
            except json.JSONDecodeError:
                payload = {"raw": task["payload"]}

            explanation = await generate_explanation(payload)
            result = {
                "task_id": task["id"],
                "success": True,
                "output": json.dumps(
                    {"explanation": explanation, **payload},
                    ensure_ascii=False,
                ),
                "agent_id": "llm-agent-1",
            }
            await nc.publish("tasks.completed", json.dumps(result).encode())
            logger.info("Explained task %s", task["id"])

    await nc.subscribe(f"tasks.process.{TASK_TYPE}", cb=handler)

    async def auction_handler(msg):
        req = json.loads(msg.data.decode())
        bid = {
            "task_id": req["task_id"],
            "agent_id": "llm-agent-1",
            "task_type": TASK_TYPE,
            "cost": 4.0,
            "skill": 0.98,
            "availability": 0.8,
        }
        await nc.publish("tasks.auction.bid", json.dumps(bid).encode())

    await nc.subscribe(f"tasks.auction.request.{TASK_TYPE}", cb=auction_handler)
    logger.info("LLM agent listening on tasks.process.%s", TASK_TYPE)

    while True:
        await asyncio.sleep(3600)


if __name__ == "__main__":
    asyncio.run(main())
