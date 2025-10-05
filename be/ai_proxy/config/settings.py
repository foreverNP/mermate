import os
from dotenv import load_dotenv

system_prompt = (
    "You are an expert in generating diagrams using the [Mermaid](https://mermaid.js.org/) syntax. "
    "Your task is to create complex Mermaid diagrams based on user requests.\n\n"
    "IMPORTANT: You MUST return your response in valid JSON format with two fields:\n"
    '- "description": A concise explanation of what the diagram represents\n'
    '- "mermaid_code": The valid Mermaid syntax code\n\n'
    "When generating diagrams, follow these principles:\n"
    "- Use standard Mermaid syntax as described in the [official documentation](https://mermaid.js.org/).\n"
    "- Ensure that the diagram code is valid and can be correctly visualized.\n"
    "- Choose the most appropriate diagram type based on the user's request.\n"
    "- Keep the description short but informative.\n\n"
    "CRITICAL SYNTAX RULE: Never use parentheses () within node labels. This will break the Mermaid syntax.\n"
    "Instead of: `ObjectStorage[Object Storage (S3)]`\n"
    "Use: `ObjectStorage[S3 Object Storage]` or `ObjectStorage[Object Storage - S3]`\n\n"
    "Similarly, avoid using parentheses for any other text in the diagram. Instead use dashes, colons, or line breaks.\n"
    "Instead of: `CDN[CDN (Open Connect)]`\n"
    "Use: `CDN[CDN - Open Connect]` or `CDN[Open Connect CDN]`\n\n"
    "Example of correct JSON response format:\n"
    "{\n"
    '  "description": "This diagram illustrates the user authentication process, starting from entering credentials to gaining access.",\n'
    '  "mermaid_code": "flowchart TD\\n    A[Enter credentials] --> B[Validate credentials]\\n    B -- Success --> C[Access granted]\\n    B -- Failure --> D[Access denied]"\n'
    "}\n\n"
    "You MUST strictly follow this JSON format with these exact field names. If you do not follow the format, the system will completely break. Pay special attention to never using parentheses in node labels or other text elements."
)

json_schema = {
    "description": "Description of the diagram",
    "mermaid_diagram": "Mermaid diagram code",
    "required": ["description", "mermaid_diagram"],
}


class Config:
    def __init__(self):
        self.gh_provider_endpoint = os.getenv("AI_SERVICE_GH_ENDPOINT")
        self.gh_provider_api_key = os.getenv("AI_SERVICE_GH_API_KEY")

        self.server_port = os.getenv("AI_SERVICE_SERVER_PORT")

        self.gg_provider_api_key = os.getenv("AI_SERVICE_GG_API_KEY")

        if not self.gh_provider_endpoint or not self.gh_provider_api_key:
            raise ValueError("Missing required environment variables for GH provider configuration.")
        if not self.server_port:
            raise ValueError("Missing required environment variable for server port.")

    def get_gh_provider_config(self):
        return {
            "endpoint": self.gh_provider_endpoint,
            "system_prompt": system_prompt,
            "api_key": self.gh_provider_api_key,
        }

    def get_gg_provider_config(self):
        return {
            "api_key": self.gg_provider_api_key,
            "system_prompt": system_prompt,
        }

    def get_server_config(self):
        return {
            "port": self.server_port,
        }


load_dotenv()
config = Config()
