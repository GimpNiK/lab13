import os
import httpx
from fastapi import FastAPI, Request, Form
from fastapi.responses import HTMLResponse
from fastapi.templating import Jinja2Templates

ORCHESTRATOR_URL = os.getenv("ORCHESTRATOR_URL", "http://localhost:8000")

app = FastAPI(title="MAS Monitoring Panel")
templates = Jinja2Templates(directory=os.path.join(os.path.dirname(__file__), "templates"))


@app.get("/", response_class=HTMLResponse)
async def dashboard(request: Request):
    async with httpx.AsyncClient(timeout=60.0) as client:
        agents = (await client.get(f"{ORCHESTRATOR_URL}/agents")).json()
        stats = (await client.get(f"{ORCHESTRATOR_URL}/stats")).json()
    return templates.TemplateResponse(
        "dashboard.html",
        {"request": request, "agents": agents, "stats": stats, "orchestrator": ORCHESTRATOR_URL},
    )


@app.post("/run-pipeline", response_class=HTMLResponse)
async def run_pipeline(
    request: Request,
    user_id: str = Form("u1"),
    preferences: str = Form("tech,books"),
):
    prefs = [p.strip() for p in preferences.split(",") if p.strip()]
    body = {"user_id": user_id, "age": 25, "preferences": prefs, "history": []}
    async with httpx.AsyncClient(timeout=120.0) as client:
        agents = (await client.get(f"{ORCHESTRATOR_URL}/agents")).json()
        stats = (await client.get(f"{ORCHESTRATOR_URL}/stats")).json()
        try:
            pipeline_result = (await client.post(f"{ORCHESTRATOR_URL}/pipeline/run", json=body)).json()
        except Exception as e:
            pipeline_result = {"success": False, "error": str(e)}

    return templates.TemplateResponse(
        "dashboard.html",
        {
            "request": request,
            "agents": agents,
            "stats": stats,
            "orchestrator": ORCHESTRATOR_URL,
            "pipeline_result": pipeline_result,
        },
    )
