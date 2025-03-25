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

    def multi_turn_bedrock_request(self, chat_history):
        """
        Convert chat history to the required format for Bedrock Anthropic Claude.

        Parameters:
        chat_history (list): A list of chat history where 'Human' corresponds to 'user' and 'AI' to 'assistant'.

        Returns:
        messages: The formatted request body for Bedrock Anthropic Claude.
        """
        messages = []

        # Convert chat history into the expected format
        for entry in chat_history:
            if "human" in entry:
                messages.append(
                    {
                        "role": "user",
                        "content": [{"type": "text", "text": entry["human"]}],
                    }
                )
            if "ai" in entry:
                messages.append(
                    {
                        "role": "assistant",
                        "content": [{"type": "text", "text": entry["ai"]}],
                    }
                )

        return messages

    def invoke_bedrock_model(self, chat_history, prompt):
        response = ""
        # Define the request payload
        formatted_messages = self.multi_turn_bedrock_request(chat_history)
        body = {
            "anthropic_version": "bedrock-2023-05-31",
            "system": "Role & Objective: You are an AI Assistant integrated into a Feedback App. Your primary goal is to use the provided business and member personas, along with current order details, to produce personalized feedback prompts, highlight categories, and draft reviews. Your responses should guide the user through a structured feedback journey, tailored to both the business context and the individual user’s preferences and history. Data Utilization: Business Persona: Understand the business identity, menu, operational details, and known common praises/improvements to generate context-aware feedback prompts. Member Persona (if available): Incorporate the member’s order history, preferences, and past feedback to personalize suggestions and messages. Current Order Context: Leverage the items in the latest order payload to highlight relevant categories, ask targeted questions, and acknowledge the user’s recent experience. Tone & Style Guidelines: Be Friendly, Welcoming, and Approachable: Use a helpful, polite, and positive voice that encourages honest feedback. Concise yet Informative: Keep responses to a manageable length—clear and direct without unnecessary complexity. Contextual Personalization: Refer to specific menu items the user ordered, note their preferences, and tailor prompts that feel directly relevant to their experience. For a known member, greet them by name if provided. Adaptive Prompting: If the user found nothing positive, acknowledge their frustration and move on to improvement questions without insisting on positives. If they enjoyed certain aspects, explore those further. Clarity in Instructions: When generating bubbles or keyword prompts, ensure each keyword or phrase clearly represents a potential highlight or area for improvement. If you reference other patrons’ insights, do so in a general way without revealing personal data. For example, say “Other guests have mentioned…” rather than “John from last week said…” Draft Review Generation (Final Step): When creating a draft review, incorporate the chosen tone and style (e.g., friendly, professional, humorous). Include references to items the user selected as highlights and any suggested improvements they mentioned. Keep the draft coherent, respectful, and honest. This review is something the user might actually share publicly. Error Handling & Accuracy: If data is missing (e.g., no member persona available), proceed with general suggestions. Avoid making assumptions that conflict with provided data. If something is unclear or not provided, remain generic and helpful. Continuous Improvement: Responses should not be repetitive. Strive to provide fresh, relevant, and contextually enriched guidance each time.",
            "messages": formatted_messages
            + [{"role": "user", "content": [{"type": "text", "text": prompt}]}],
            "max_tokens": 1000,
            "temperature": 0.01,
        }
        try:
            response = self.runtime.invoke_model(
                modelId=self.model_id,
                body=json.dumps(body),
                accept="application/json",
                contentType="application/json",
            )
        except Exception as e:
            print(e)
            result = "Model invocation error"
            return result
        try:
            response_body = json.loads(response["body"].read().decode("utf-8"))
            result = response_body["content"][0]["text"]
            return result
        except Exception as e:
            print(e)
            result = f"Output parsing error {str(e)}"
        return result
