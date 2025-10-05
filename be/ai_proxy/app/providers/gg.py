from google import genai
from google.genai import types
from google.genai import errors

from config.settings import config
from app.domain.domain import ModelInfo


gg_provider_config = config.get_gg_provider_config()

client = genai.Client(
    api_key=gg_provider_config["api_key"],
)


# https://googleapis.github.io/python-genai/#chats
def get_response(model: ModelInfo, prompt: str):
    contents = [
        types.Content(
            role="user",
            parts=[
                types.Part.from_text(text=prompt),
            ],
        ),
    ]
    generate_content_config = types.GenerateContentConfig(
        system_instruction=gg_provider_config["system_prompt"],
        response_mime_type="text/plain",
        # response_mime_type="application/json",
    )

    try:
        response = client.models.generate_content(
            model=model.name,
            contents=contents,
            config=generate_content_config,
        )
        return response.text
    except errors.APIError as e:
        error_message = f"API Error: {e.code} - {e.message}"
        raise ValueError(f"Failed to get response from model {model.name}: {error_message}") from e


# To get the list of
# response = client.models.list(config={"page_size": 1000})
# print(response.page)
