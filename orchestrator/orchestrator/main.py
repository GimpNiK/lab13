import asyncio
import json
import os
import uuid
from contextlib import asynccontextmanager
from typing import Any, Optional

import nats
import redis.asyncio as aioredis
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from orchestrator.auction import AuctionManager
from orchestrator.pipeline import RecommendationPipeline, PIPELINE_STAGES
from orchestrator.scaling import DockerScaler
from orchestrator.tracing import setup_tracing

NATS_URL = os.getenv("NATS_URL", "nats://localhost:4222")
REDIS_URL = os.getenv("REDIS_URL", "redis://localhost:6379")


class AgentOrchestrator:
    def __init__(self):
        self.nc: Optional[nats.NATS] = None
        self.redis: Optional[aioredis.Redis] = None
        self.results: dict[str, asyncio.Future] = {}
        self.auction: Optional[AuctionManager] = None
        self.scaler = DockerScaler()
        self.tracer = setup_tracing("orchestrator")
        self.stats = {"tasks_sent": 0, "tasks_completed": 0, "pipelines_run": 0}

    async def connect(self):
        self.nc = await nats.connect(NATS_URL)
        self.redis = aioredis.from_url(REDIS_URL, decode_responses=True)
        self.auction = AuctionManager(self.nc)
        await self.auction.start()
        await self.nc.subscribe("tasks.completed", cb=self.on_result)

    async def on_result(self, msg):
        result = json.loads(msg.data.decode())
        task_id = result["task_id"]
        if task_id in self.results:
            self.results[task_id].set_result(result)
            del self.results[task_id]
        self.scaler.track_dequeue()
        self.stats["tasks_completed"] += 1
        await self.redis.lpush(
            "orchestrator:results",
            json.dumps(result, ensure_ascii=False),
        )
        await self.redis.ltrim("orchestrator:results", 0, 99)

    async def send_task(self, task_type: str, payload: str, timeout: int = 30) -> dict:
        task_id = str(uuid.uuid4())
        task = {"id": task_id, "type": task_type, "payload": payload}
        future = asyncio.get_event_loop().create_future()
        self.results[task_id] = future
        self.scaler.track_enqueue()
        self.stats["tasks_sent"] += 1
        scale_info = self.scaler.maybe_scale(
            "similar-users-finder" if task_type == "find_similar_users" else "user-data-collector"
        )
        subject = f"tasks.process.{task_type}"
        await self.nc.publish(subject, json.dumps(task).encode())
        try:
            result = await asyncio.wait_for(future, timeout)
            result["scale_info"] = scale_info
            return result
        except asyncio.TimeoutError:
            self.results.pop(task_id, None)
            raise TimeoutError(f"Task {task_id} timed out after {timeout}s")

    async def send_task_auction(self, task_type: str, payload: str, timeout: int = 30) -> dict:
        task_id = str(uuid.uuid4())
        bid = await self.auction.select_agent(task_id, task_type, payload)
        result = await self.send_task(task_type, payload, timeout)
        if bid:
            result["auction_winner"] = bid.agent_id
            result["auction_score"] = bid.score
        return result


orch: Optional[AgentOrchestrator] = None
pipeline_runner: Optional[RecommendationPipeline] = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    global orch, pipeline_runner
    orch = AgentOrchestrator()
    await orch.connect()
    pipeline_runner = RecommendationPipeline(orch)
    yield
    if orch and orch.nc:
        await orch.nc.close()


app = FastAPI(
    title="Recommendation MAS Orchestrator",
    description="Вариант 4: система рекомендаций",
    lifespan=lifespan,
)


class UserRequest(BaseModel):
    user_id: str = "u1"
    age: int = 25
    preferences: list[str] = ["tech", "books"]
    history: list[str] = ["item-101"]


@app.get("/health")
async def health():
    return {"status": "ok", "nats": NATS_URL}


@app.get("/agents")
async def agents_status():
    return {
        "agents": [
            {"id": "user-data-collector", "task": "collect_user_data", "lang": "go"},
            {"id": "similar-users-finder", "task": "find_similar_users", "lang": "go", "redis": True},
            {"id": "recommendation-generator", "task": "generate_recommendations", "lang": "go"},
            {"id": "relevance-evaluator", "task": "evaluate_relevance", "lang": "go"},
            {"id": "llm-agent", "task": "explain_recommendations", "lang": "python"},
        ],
        "pipeline": [{"type": t, "title": title} for t, title in PIPELINE_STAGES],
    }


@app.get("/stats")
async def stats():
    recent = await orch.redis.lrange("orchestrator:results", 0, 9)
    return {
        "orchestrator": orch.stats,
        "queue_length": orch.scaler.queue_length,
        "scale_threshold": orch.scaler.threshold,
        "recent_results": [json.loads(r) for r in recent],
    }


@app.post("/pipeline/run")
async def run_pipeline(req: UserRequest):
    orch.stats["pipelines_run"] += 1
    try:
        result = await pipeline_runner.run(req.model_dump())
        return result
    except TimeoutError as e:
        raise HTTPException(status_code=504, detail=str(e))


@app.post("/task/{task_type}")
async def run_single_task(task_type: str, body: dict[str, Any]):
    payload = json.dumps(body)
    try:
        return await orch.send_task_auction(task_type, payload)
    except TimeoutError as e:
        raise HTTPException(status_code=504, detail=str(e))


@app.get("/scale/check")
async def scale_check():
    return orch.scaler.maybe_scale()
