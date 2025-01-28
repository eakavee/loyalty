import json
import boto3
from typing import Dict
import os


class BedrockClient:
    """AWS Bedrock Client"""

    def __init__(self, region: str, agent_id: str, agent_alias_id: str):
        session = boto3.Session()
        if os.getenv("AWS_PROFILE"):  # for local development
            session = boto3.Session(profile_name=os.getenv("AWS_PROFILE"))
        self.agent = session.client(service_name="bedrock-agent", region_name=region)
        self.runtime = session.client("bedrock-agent-runtime", region_name=region)
        self.agent_id = agent_id
        self.agent_alias_id = agent_alias_id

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

    def invoke(self, prompt: str, session_id: str, end_session: bool = False) -> str:
        """Invoke Bedrock agent and process response"""
        try:
            response = self.runtime.invoke_agent(
                inputText=prompt,
                agentId=self.agent_id,
                agentAliasId=self.agent_alias_id,
                sessionId=session_id,
                enableTrace=False,
                endSession=end_session,
            )

            for event in response["completion"]:
                if "chunk" in event:
                    try:
                        return json.loads(event["chunk"]["bytes"].decode("utf8"))
                    except json.JSONDecodeError:
                        return event["chunk"]["bytes"].decode("utf8")
            raise Exception("No valid response from agent")
        except Exception as e:
            raise Exception(f"Agent invocation failed: {str(e)}")
