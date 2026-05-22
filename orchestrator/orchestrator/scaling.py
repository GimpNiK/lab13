import os
import logging

logger = logging.getLogger(__name__)


class DockerScaler:
    """Динамическое масштабирование агентов через Docker API."""

    def __init__(self):
        self.threshold = int(os.getenv("SCALE_QUEUE_THRESHOLD", "5"))
        self.project = os.getenv("COMPOSE_PROJECT_NAME", "lab13")
        self._docker = None
        self._queue_len = 0

    def _client(self):
        if self._docker is None:
            try:
                import docker

                self._docker = docker.from_env()
            except Exception as e:
                logger.warning("Docker API unavailable: %s", e)
        return self._docker

    def track_enqueue(self):
        self._queue_len += 1

    def track_dequeue(self):
        self._queue_len = max(0, self._queue_len - 1)

    @property
    def queue_length(self) -> int:
        return self._queue_len

    def maybe_scale(self, service_name: str = "similar-users-finder") -> dict:
        if self._queue_len <= self.threshold:
            return {"scaled": False, "queue": self._queue_len}

        client = self._client()
        if client is None:
            return {"scaled": False, "reason": "docker_unavailable", "queue": self._queue_len}

        container_name = f"{self.project}-{service_name}-scale-{self._queue_len}"
        try:
            running = client.containers.list(
                filters={"label": f"com.docker.compose.service={service_name}"}
            )
            if running:
                image = running[0].image.tags[0] if running[0].image.tags else running[0].image.id
            else:
                image = f"{self.project}-{service_name}"
            client.containers.run(
                image,
                name=container_name,
                detach=True,
                network=f"{self.project}_default",
                environment={
                    "NATS_URL": "nats://nats:4222",
                    "REDIS_URL": "redis:6379",
                    "OTEL_EXPORTER_OTLP_ENDPOINT": "jaeger:4317",
                    "AGENT_ID": f"{service_name}-scaled",
                    "TASK_TYPE": "find_similar_users",
                },
                remove=True,
            )
            return {
                "scaled": True,
                "container": container_name,
                "queue": self._queue_len,
            }
        except Exception as e:
            logger.warning("Scale failed: %s", e)
            return {"scaled": False, "error": str(e), "queue": self._queue_len}
