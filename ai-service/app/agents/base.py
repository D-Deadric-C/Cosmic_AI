"""Generic LangGraph agent: intake → plan → reason/act ↔ tools → reflect → finalize.

Concrete agents (coding, research, document, data, presentation) register a tool
set and a system persona; the graph topology is shared.
"""
from __future__ import annotations

from typing import Annotated, Any, Callable, TypedDict

from langgraph.graph import END, StateGraph


class AgentState(TypedDict, total=False):
    input: str
    system: str
    plan: list[str]
    messages: Annotated[list[dict[str, Any]], "append"]
    scratchpad: list[dict[str, Any]]
    tool_results: list[dict[str, Any]]
    steps: int
    max_steps: int
    output: str


# A Tool is a callable taking JSON-able args and returning a JSON-able result.
Tool = Callable[[dict[str, Any]], Any]

# An LLM is a callable: (system, messages) -> assistant_text. Injected so the
# graph stays provider-agnostic (routed through the Go gateway in production).
LLM = Callable[[str, list[dict[str, Any]]], str]


def build_agent_graph(llm: LLM, tools: dict[str, Tool]):
    """Compile a reusable agent graph bound to an LLM and tool set."""

    def intake(state: AgentState) -> AgentState:
        state.setdefault("messages", [])
        state.setdefault("scratchpad", [])
        state.setdefault("tool_results", [])
        state["steps"] = 0
        state["max_steps"] = state.get("max_steps", 8)
        state["messages"].append({"role": "user", "content": state["input"]})
        return state

    def plan(state: AgentState) -> AgentState:
        prompt = (
            "Decompose the task into an ordered list of concise steps. "
            "Return one step per line.\n\nTask: " + state["input"]
        )
        text = llm(state.get("system", ""), [{"role": "user", "content": prompt}])
        state["plan"] = [ln.strip("-• ").strip() for ln in text.splitlines() if ln.strip()]
        return state

    def reason(state: AgentState) -> AgentState:
        state["steps"] = state.get("steps", 0) + 1
        # The model decides whether to call a tool or produce the final answer.
        # Tool routing is handled by `should_continue`; here we record a turn.
        text = llm(state.get("system", ""), state["messages"])
        state["messages"].append({"role": "assistant", "content": text})
        state["scratchpad"].append({"reasoning": text})
        state["output"] = text
        return state

    def act(state: AgentState) -> AgentState:
        # Placeholder tool dispatch: a production build parses a structured
        # tool_call from the model. Here we run the first registered tool once
        # to demonstrate the wiring.
        for name, tool in tools.items():
            result = tool({"query": state["input"]})
            state["tool_results"].append({"tool": name, "result": result})
            state["messages"].append(
                {"role": "tool", "content": f"{name} -> {result}"}
            )
            break
        return state

    def reflect(state: AgentState) -> AgentState:
        return state

    def finalize(state: AgentState) -> AgentState:
        if not state.get("output"):
            state["output"] = "(no output)"
        return state

    def should_act(state: AgentState) -> str:
        if state.get("steps", 0) >= state.get("max_steps", 8):
            return "reflect"
        if tools and not state.get("tool_results"):
            return "act"
        return "reflect"

    g = StateGraph(AgentState)
    g.add_node("intake", intake)
    g.add_node("plan", plan)
    g.add_node("reason", reason)
    g.add_node("act", act)
    g.add_node("reflect", reflect)
    g.add_node("finalize", finalize)

    g.set_entry_point("intake")
    g.add_edge("intake", "plan")
    g.add_edge("plan", "reason")
    g.add_conditional_edges("reason", should_act, {"act": "act", "reflect": "reflect"})
    g.add_edge("act", "reason")
    g.add_edge("reflect", "finalize")
    g.add_edge("finalize", END)

    return g.compile()
