from dataclasses import dataclass
from typing import Optional


@dataclass
class RateLimits:
    requests_per_minute: int
    requests_per_day: int
    tokens_per_request_in: int
    tokens_per_request_out: int
    concurrent_requests: int


@dataclass
class ModelInfo:
    name: str
    api_version: Optional[str]
    rate_limits: RateLimits
    priority: int  # Higher number indicates higher priority
    provider: str
    avg_latency: Optional[float] = 0  # Average latency in seconds
    request_count: int = 0  # Number of requests processed


@dataclass
class DiagramResponse:
    description: str
    mermaid_diagram: str
