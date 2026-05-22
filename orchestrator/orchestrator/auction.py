import asyncio
import json
from dataclasses import dataclass
from typing import Optional


@dataclass
class Bid:
    task_id: str
    agent_id: str
    task_type: str
    cost: float
    skill: float
    availability: float

    @property
    def score(self) -> float:
        """Меньше cost и выше skill/availability — лучше."""
        return (self.skill * self.availability) / max(self.cost, 0.01)


class AuctionManager:
    """Сбор ставок агентов и выбор исполнителя."""

    def __init__(self, nc, timeout_sec: float = 2.0):
        self.nc = nc
        self.timeout_sec = timeout_sec
        self._bids: dict[str, list[Bid]] = {}
        self._sub = None

    async def start(self):
        async def on_bid(msg):
            data = json.loads(msg.data.decode())
            bid = Bid(
                task_id=data["task_id"],
                agent_id=data["agent_id"],
                task_type=data["task_type"],
                cost=float(data["cost"]),
                skill=float(data["skill"]),
                availability=float(data["availability"]),
            )
            self._bids.setdefault(bid.task_id, []).append(bid)

        self._sub = await self.nc.subscribe("tasks.auction.bid", cb=on_bid)

    async def select_agent(self, task_id: str, task_type: str, payload: str) -> Optional[Bid]:
        self._bids[task_id] = []
        request = {
            "task_id": task_id,
            "task_type": task_type,
            "payload": payload,
            "timeout_ms": int(self.timeout_sec * 1000),
        }
        subject = f"tasks.auction.request.{task_type}"
        await self.nc.publish(subject, json.dumps(request).encode())
        await asyncio.sleep(self.timeout_sec)
        bids = self._bids.get(task_id, [])
        if not bids:
            return None
        return max(bids, key=lambda b: b.score)
