from fastapi import APIRouter, HTTPException
from pydantic import BaseModel

from app.agents.base import build_agent_graph
from app.agents.registry import REGISTRY

router = APIRouter(prefix="/v1/agents", tags=["agents"])


@router.get("")
async def list_agents() -> dict:
    return {
        "agents": [
            {"type": s.type, "name": s.name, "description": s.description}
            for s in REGISTRY.values()
        ]
    }


class RunRequest(BaseModel):
    agent_type: str
    input: str
    max_steps: int = 8


@router.post("/runs")
async def run_agent(req: RunRequest) -> dict:
    spec = REGISTRY.get(req.agent_type)
    if spec is None:
        raise HTTPException(status_code=404, detail="unknown agent_type")

    # In production the LLM callable is routed through the Go gateway (BYO keys).
    # Here we use a deterministic echo LLM so the graph is runnable end-to-end.
    def echo_llm(system: str, messages: list[dict]) -> str:
        last = messages[-1]["content"] if messages else ""
        return f"[{spec.name}] {last[:200]}"

    graph = build_agent_graph(echo_llm, spec.tools)
    final = graph.invoke(
        {"input": req.input, "system": spec.system, "max_steps": req.max_steps}
    )
    return {
        "agent_type": req.agent_type,
        "plan": final.get("plan", []),
        "steps": final.get("steps", 0),
        "tool_results": final.get("tool_results", []),
        "output": final.get("output", ""),
    }
