from azure.ai.inference import ChatCompletionsClient
from azure.core.credentials import AzureKeyCredential
from azure.core.exceptions import HttpResponseError
from azure.core.pipeline.policies import RetryPolicy

# from azure.ai.inference.models import JsonSchemaFormat
from azure.ai.inference.models import UserMessage

from config.settings import config
from app.domain.domain import ModelInfo

gh_provider_config = config.get_gh_provider_config()


class CustomRetryPolicy(RetryPolicy):
    def __init__(self, **kwargs):
        super().__init__(**kwargs)
        self._respect_retry_after_header = False


client = ChatCompletionsClient(
    endpoint=gh_provider_config["endpoint"],
    credential=AzureKeyCredential(gh_provider_config["api_key"]),
    api_version="2025-03-01-preview",
    retry_policy=CustomRetryPolicy(),
)


def get_response(model: ModelInfo, prompt: str):
    try:
        response = client.complete(
            messages=[
                # {
                #     "role": "system",
                #     "content": system_prompt,
                # },
                # {
                #     "role": "user",
                #     "content": system_prompt + "User request: " + prompt,
                # },
                UserMessage(gh_provider_config["system_prompt"] + "User request: " + prompt),
            ],
            # response_format=JsonSchemaFormat(
            #     name="MermaidDiagram_JSON_Schema",
            #     schema=json_schema,
            #     description="Structured response containing a description of the diagram and the complex diagram code in Mermaid syntax",
            #     strict=True,
            # ),
            model=model.name,
            temperature=1,
            # max_tokens=model.rate_limits.tokens_per_request_out,
        )

        return response.choices[0].message.content
    except HttpResponseError as e:
        raise ValueError(f"Failed to get response from model {model.name}: {e.message}; Status code: {e.status_code} ({e.reason})") from e
