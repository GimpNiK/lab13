import json
import uuid
from typing import Any


PIPELINE_STAGES = [
    ("collect_user_data", "Сбор данных о пользователе"),
    ("find_similar_users", "Поиск похожих пользователей"),
    ("generate_recommendations", "Генерация рекомендаций"),
    ("evaluate_relevance", "Оценка релевантности"),
    ("explain_recommendations", "LLM-объяснение рекомендаций"),
]


class RecommendationPipeline:
    """Цепочка: collect → similar → generate → evaluate → llm explain."""

    def __init__(self, orchestrator):
        self.orch = orchestrator

    async def run(self, user_payload: dict) -> dict[str, Any]:
        tracer = self.orch.tracer
        history = []

        with tracer.start_as_current_span("pipeline.recommendation") as root:
            root.set_attribute("user.id", user_payload.get("user_id", "unknown"))

            payload = json.dumps(user_payload)
            for task_type, title in PIPELINE_STAGES:
                with tracer.start_as_current_span(f"stage.{task_type}") as span:
                    span.set_attribute("stage.title", title)
                    result = await self.orch.send_task_auction(task_type, payload)
                    history.append(
                        {
                            "stage": task_type,
                            "title": title,
                            "agent": result.get("agent_id"),
                            "success": result.get("success"),
                            "output_preview": str(result.get("output", ""))[:200],
                        }
                    )
                    if not result.get("success"):
                        return {
                            "success": False,
                            "failed_stage": task_type,
                            "history": history,
                        }
                    payload = result["output"]

            final = json.loads(payload) if isinstance(payload, str) else payload
            return {
                "success": True,
                "history": history,
                "result": final,
            }
