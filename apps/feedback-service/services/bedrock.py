import json
import boto3
from typing import Dict
import os


class BedrockClient:
    """AWS Bedrock Client"""

    def __init__(self, region: str, model_id: str):
        session = boto3.Session()
        if os.getenv("AWS_PROFILE"):  # for local development
            session = boto3.Session(profile_name=os.getenv("AWS_PROFILE"))
        self.agent = session.client(service_name="bedrock-agent", region_name=region)
        self.runtime = session.client(
            service_name="bedrock-runtime", region_name=region
        )
        self.model_id = model_id

    def get_prompt(self, prompt_name: str) -> Dict:
        """Fetch prompt from Bedrock agent"""
        try:
            response = self.agent.list_prompts(maxResults=10)
            for prompt in response.get("promptSummaries", []):
                if prompt["name"] == prompt_name:
                    return self.agent.get_prompt(promptIdentifier=prompt["id"])
            raise Exception(f"Prompt '{prompt_name}' not found")
        except Exception as e:
            raise Exception(f"Failed to get prompt: {str(e)}")

    def invoke_bedrock_model(self, prompt, temperature=0, top_p=0.9):
        response = ""
        try:
            response = self.runtime.converse(
                modelId=self.model_id,
                messages=[{"role": "user", "content": [{"text": prompt}]}],
                inferenceConfig={
                    "temperature": temperature,
                    "topP": top_p,
                },
            )
        except Exception as e:
            print(e)
            result = "Model invocation error"
        try:
            result = response["output"]["message"]["content"][0]["text"]
            return json.loads(result)
        except Exception as e:
            print(e)
            result = f"Output parsing error {str(e)}"
        return result
