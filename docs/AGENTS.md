# Агенты системы рекомендаций (вариант 4)

| Агент | Роль | Вход | Выход | Тип |
|-------|------|------|-------|-----|
| user-data-collector | Сбор и нормализация профиля | JSON пользователя | UserProfile | валидатор |
| similar-users-finder | Поиск похожих пользователей | UserProfile | similar_users (+ Redis кэш) | анализатор |
| recommendation-generator | Генерация рекомендаций | similar_users | recommendations | исполнитель |
| relevance-evaluator | Оценка релевантности | recommendations | scored_items, avg_relevance | валидатор |
| llm-agent | Объяснение рекомендаций | scored_items | explanation (LLM) | LLM |

## Pipeline

```
collect_user_data → find_similar_users → generate_recommendations → evaluate_relevance → explain_recommendations
```

## NATS subjects

- `tasks.process.{task_type}` — задача агенту
- `tasks.completed` — результат
- `tasks.auction.request.{task_type}` — запрос ставок
- `tasks.auction.bid` — ставки агентов

## Повышенная сложность

1. **3–5 агентов Go + LLM** — 4 Go-микросервиса + Python LLM
2. **Pipeline** — `orchestrator/pipeline.py`
3. **Jaeger** — OpenTelemetry в агентах и оркестраторе
4. **Redis state** — `similar-users-finder` (кэш + счётчики)
5. **Масштабирование** — Docker API при длине очереди > N
6. **Аукцион** — `orchestrator/auction.py`
7. **LLM** — Ollama (fallback без API)
8. **Веб-панель** — FastAPI + Jinja2 на :8080
