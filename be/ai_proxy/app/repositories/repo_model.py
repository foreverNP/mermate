from typing import Dict, List, Optional
from app.domain.domain import ModelInfo, RateLimits
import logging
from utils.logger import get_logger

logger = get_logger(__name__)


class ModelsRepository:
    def __init__(self):
        self.providers: Dict[str, List[ModelInfo]] = {}
        self._init_models()

    def _init_models(self):
        ########################## Initialize models for the "gh" provider ##########################
        self.add_model(
            ModelInfo(
                name="Mistral-Large-2411",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=50,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=4000,
                    concurrent_requests=2,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="DeepSeek-V3",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=50,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=4000,
                    concurrent_requests=2,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="DeepSeek-R1",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=1,
                    requests_per_day=8,
                    tokens_per_request_in=4000,
                    tokens_per_request_out=4000,
                    concurrent_requests=1,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="o1-preview",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=1,
                    requests_per_day=8,
                    tokens_per_request_in=4000,
                    tokens_per_request_out=4000,
                    concurrent_requests=1,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="o1-mini",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=2,
                    requests_per_day=12,
                    tokens_per_request_in=4000,
                    tokens_per_request_out=4000,
                    concurrent_requests=1,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="gpt-4o",
                api_version=None,
                priority=1,
                provider="gh",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=50,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=4000,
                    concurrent_requests=2,
                ),
            ),
        )
        ########################## Initialize models for the "gg" provider ##########################
        self.add_model(
            ModelInfo(
                name="models/gemini-2.5-pro-exp-03-25",
                api_version=None,
                priority=1,
                provider="gg",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=25,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=8000,
                    concurrent_requests=2,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="models/gemini-2.5-flash-preview-04-17",
                api_version=None,
                priority=1,
                provider="gg",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=500,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=8000,
                    concurrent_requests=2,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="models/gemini-2.0-flash-thinking-exp-01-21",
                api_version=None,
                priority=1,
                provider="gg",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=1500,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=8000,
                    concurrent_requests=2,
                ),
            ),
        )
        self.add_model(
            ModelInfo(
                name="gemini-2.0-flash",
                api_version=None,
                priority=1,
                provider="gg",
                rate_limits=RateLimits(
                    requests_per_minute=10,
                    requests_per_day=1500,
                    tokens_per_request_in=8000,
                    tokens_per_request_out=8000,
                    concurrent_requests=2,
                ),
            ),
        )

    def add_model(self, model_info: ModelInfo):
        if model_info.provider not in self.providers:
            self.providers[model_info.provider] = []
        self.providers[model_info.provider].append(model_info)

    def get_model(self, provider: str, model_name: str) -> Optional[ModelInfo]:
        models = self.providers.get(provider, [])
        for model in models:
            if model.name == model_name:
                return model
        return None

    def update_model_limits(self, provider: str, model_name: str, rate_limits: RateLimits) -> bool:
        model = self.get_model(provider, model_name)
        if model:
            model.rate_limits = rate_limits
            return True
        return False

    def update_model_priority(self, provider: str, model_name: str, priority: int) -> bool:
        model = self.get_model(provider, model_name)
        if model:
            model.priority = priority
            return True
        return False

    def update_model_latency_and_request_count(self, provider: str, model_name: str, latency: float) -> bool:
        model = self.get_model(provider, model_name)
        if model:
            model.request_count += 1
            model.avg_latency = (
                latency if model.avg_latency == 0 else ((model.avg_latency * (model.request_count - 1)) + latency) / model.request_count
            )

            logger.log_with_extra(
                logging.DEBUG,
                f"Updated latency for {model_name}: last={latency:.2f}s, avg={model.avg_latency:.2f}s over {model.request_count} requests",
                extra_data={
                    "model_name": model_name,
                    "provider": model.provider,
                },
            )
            return True
        return False

    def get_model_limits(self, provider: str, model_name: str) -> Optional[RateLimits]:
        models = self.providers.get(provider, [])
        for model in models:
            if model.name == model_name:
                return model.rate_limits
        return None

    def get_provider_models(self, provider: str) -> List[ModelInfo]:
        return self.providers.get(provider, [])
