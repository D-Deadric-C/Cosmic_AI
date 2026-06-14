"""Agent roster: personas + tool sets for each agent type."""
from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Callable

Tool = Callable[[dict[str, Any]], Any]


@dataclass
class AgentSpec:
    type: str
    name: str
    description: str
    system: str
    tools: dict[str, Tool] = field(default_factory=dict)


# Lightweight placeholder tools. In production these call the Go gateway
# (KB search, memory, web search) or sandboxed executors.
def _noop_tool(label: str) -> Tool:
    def _t(args: dict[str, Any]) -> str:
        return f"[{label}] handled: {args.get('query', '')[:80]}"

    return _t


REGISTRY: dict[str, AgentSpec] = {
    "coding": AgentSpec(
        type="coding",
        name="Coding Agent",
        description="Generate, refactor, debug and edit code across a project.",
        system="You are an expert software engineer. Plan, then make minimal, correct edits.",
        tools={"search_code": _noop_tool("search_code"), "read_file": _noop_tool("read_file")},
    ),
    "research": AgentSpec(
        type="research",
        name="Research Agent",
        description="Multi-source research with citations.",
        system="You are a meticulous research assistant. Always cite sources.",
        tools={"web_search": _noop_tool("web_search"), "kb_search": _noop_tool("kb_search")},
    ),
    "document": AgentSpec(
        type="document",
        name="Document Agent",
        description="Summarize, rewrite, cite and extract over documents.",
        system="You are a precise document analyst.",
        tools={"chunk_search": _noop_tool("chunk_search")},
    ),
    "data": AgentSpec(
        type="data",
        name="Data Analysis Agent",
        description="Analyze datasets, compute statistics, produce insights.",
        system="You are a careful data analyst. Show your reasoning.",
        tools={"load_dataset": _noop_tool("load_dataset")},
    ),
    "presentation": AgentSpec(
        type="presentation",
        name="Presentation Agent",
        description="Turn content into outlines, slides and speaker notes.",
        system="You are a presentation designer.",
        tools={"outline": _noop_tool("outline")},
    ),
}
