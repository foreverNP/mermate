import logging
import random
import re
import json
import time
import base64
import requests
from typing import Optional

from app.repositories.repo_model import ModelsRepository
from app.domain.domain import ModelInfo, DiagramResponse
from app.providers.gh import get_response as gh_get_response
from app.providers.gg import get_response as gg_get_response
from utils.logger import get_logger

logger = get_logger(__name__)


class AIService:
    def __init__(self):
        self.repo = ModelsRepository()

    def _select_best_model(self, provider: str = None) -> Optional[ModelInfo]:
        if provider is None:
            provider = random.choice(["gh", "gg"])

        models = self.repo.get_provider_models(provider)
        if not models:
            logger.error(f"No models found for provider: {provider}")
            return None

        max_priority = max(model.priority for model in models)

        best_models = [model for model in models if model.priority == max_priority]

        selected_model = random.choice(best_models)
        logger.log_with_extra(
            logging.INFO,
            "Selected model",
            extra_data={"model_name": selected_model.name, "model_priority": selected_model.priority, "provider": provider},
        )

        return selected_model

    def _parse_response(self, response: str) -> DiagramResponse:
        try:
            json_match = re.search(r"({[\s\S]*})", response)
            if json_match:
                json_str = json_match.group(1)
                data = json.loads(json_str)

                # Check if the required fields exist
                if "description" in data and "mermaid_code" in data:
                    return DiagramResponse(description=data["description"].strip(), mermaid_diagram=data["mermaid_code"].strip())
                else:
                    logger.log_with_extra(logging.WARNING, "JSON found but missing required fields", extra_data={"found_fields": list(data.keys())})
            else:
                logger.warning("No JSON object found in response")

        except json.JSONDecodeError as e:
            logger.log_with_extra(logging.WARNING, "Failed to parse response as JSON", extra_data={"error": str(e)})
        except Exception as e:
            logger.warning(f"Error while parsing JSON: {e}")

        # Fallback to regex parsing if JSON parsing fails
        logger.info("Falling back to regex parsing")
        try:
            # Try to find description and diagram using the old format
            description_match = re.search(r"Description:\s*```\s*(.*?)```", response, re.DOTALL)
            description = description_match.group(1).strip() if description_match else ""

            # Try different possible patterns for mermaid code
            diagram_patterns = [
                r"mermaid code:\s*```\s*(.*?)```",
                r"mermaid_code:\s*```\s*(.*?)```",
                r"```mermaid\s*(.*?)```",
                r"```\s*(graph|flowchart|sequenceDiagram|classDiagram|stateDiagram|erDiagram|gantt|pie|gitGraph)[\s\S]*?```",
            ]

            mermaid_diagram = ""
            for pattern in diagram_patterns:
                diagram_match = re.search(pattern, response, re.DOTALL)
                if diagram_match:
                    mermaid_diagram = diagram_match.group(1).strip()
                    break

            if not description and not mermaid_diagram:
                logger.error("Failed to extract either description or mermaid diagram from response")
                raise ValueError("Could not parse AI response in any expected format")

            return DiagramResponse(description=description, mermaid_diagram=mermaid_diagram)

        except Exception as e:
            logger.log_with_extra(logging.ERROR, "Error parsing AI response with regex", extra_data={"error": str(e)})
            raise ValueError(f"Failed to parse AI response: {e}")

    # TODO: decrease dependency on mermaid.ink and use local mermaid CLI for syntax check
    def request_mermaid_syntax_check(self, mermaid_diagram):
        start = time.time()

        base64_bytes = base64.urlsafe_b64encode(mermaid_diagram.encode("utf8"))
        base64_string = base64_bytes.decode("ascii")

        url = "https://mermaid.ink/img/" + base64_string

        try:
            response = requests.get(url)
            logger.debug(f"Time taken to check syntax: {time.time() - start} seconds")

            if response.status_code == 200:
                return True

            logger.log_with_extra(
                logging.ERROR,
                "Mermaid syntax check failed",
                extra_data={
                    "description": response.text + f"status_code: {response.status_code}",
                },
            )
            return False

        except requests.exceptions.RequestException as e:
            logger.log_with_extra(
                logging.ERROR,
                "Error during Mermaid syntax check",
                extra_data={"error": str(e)},
            )
            # return true if we can't check the syntax
            return True

    def process_prompt(self, prompt: str) -> DiagramResponse:
        try:
            logger.log_with_extra(
                logging.INFO,
                "Starting to process prompt",
                extra_data={
                    "prompt_preview": prompt[:500] + "..." if len(prompt) > 500 else prompt,
                },
            )

            max_attempts = 3
            attempt = 0

            while attempt < max_attempts:
                model = self._select_best_model()
                if not model:
                    raise ValueError("No suitable model found")

                attempt += 1
                logger.log_with_extra(
                    logging.INFO,
                    f"Generation attempt {attempt}/{max_attempts}",
                    extra_data={"model_name": model.name, "provider": model.provider},
                )

                start_time = time.time()
                try:
                    if model.provider == "gh":
                        response = gh_get_response(model, prompt)
                    elif model.provider == "gg":
                        response = gg_get_response(model, prompt)
                    else:
                        raise ValueError(f"Unknown provider: {model.provider}")

                    end_time = time.time()

                    latency = end_time - start_time
                    logger.log_with_extra(
                        logging.INFO,
                        "Request completed",
                        extra_data={
                            "latency_sec": round(latency, 2),
                            "model_name": model.name,
                            "provider": model.provider,
                        },
                    )

                    self.repo.update_model_latency_and_request_count(model.provider, model.name, latency)

                    parsed_response = self._parse_response(response)

                    logger.log_with_extra(
                        logging.INFO,
                        "Parsed response successfully",
                        extra_data={
                            "description": parsed_response.description,
                            "diagram": parsed_response.mermaid_diagram,
                            "model_name": model.name,
                            "provider": model.provider,
                        },
                    )

                    # Check if the mermaid diagram is valid
                    if self.request_mermaid_syntax_check(parsed_response.mermaid_diagram):
                        logger.log_with_extra(
                            logging.INFO,
                            "Mermaid diagram validation successful",
                            extra_data={"attempt": attempt, "model_name": model.name, "provider": model.provider},
                        )
                        break
                    else:
                        logger.log_with_extra(
                            logging.WARNING,
                            "Mermaid diagram validation failed, retrying generation",
                            extra_data={"attempt": attempt, "model_name": model.name, "provider": model.provider},
                        )

                except Exception as e:
                    logger.log_with_extra(
                        logging.ERROR,
                        "Error while generating response from provider, retrying",
                        extra_data={
                            "error": str(e),
                            "attempt": attempt,
                            "model_name": model.name,
                            "provider": model.provider,
                        },
                    )
                    continue

            logger.log_with_extra(
                logging.INFO,
                "Successfully processed prompt",
                extra_data={"model_name": model.name, "provider": model.provider, "attempt": attempt},
            )
            return parsed_response

        except Exception as e:
            logger.log_with_extra(
                logging.ERROR, "Error processing prompt", extra_data={"error": str(e), "model_name": model.name, "provider": model.provider}
            )
            raise
