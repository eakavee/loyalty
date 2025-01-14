from datetime import datetime
from typing import Dict, List, Any, Optional
from services.bedrock import BedrockClient
from services.oom import OomClient
from services.dynamodb import DynamoDBClient
from flask import current_app

import json
from collections import Counter


class FeedbackService:
    """Feedback Service Logic"""

    def __init__(
        self,
        oom_client: OomClient,
        bedrock_client: BedrockClient,
        dynamodb_client: DynamoDBClient,
    ):
        self.oom = oom_client
        self.bedrock = bedrock_client
        self.dynamodb = dynamodb_client

    def start_session(self, order_id: str) -> Dict:
        """Start a new feedback session"""

        existing_feedback = self.dynamodb.get_feedback(order_id)
        current_app.logger.info(f"existing feedback: {existing_feedback}")
        if existing_feedback and existing_feedback["status"] == "completed":
            return {
                "session_id": order_id,
                "question": "Feedback session already exists",
                "options": [],
                "isFeedbackGiven": True,
            }
        order_details = self.oom.get_order(order_id) or {}
        oom_location_details = self.oom.get_location(order_details["posLocationId"])
        member_id = ""
        if order_details.get("consumer"):
            member_id = order_details.get("consumer").get("id")

        # Prepare context data
        context = {
            "MenuData": "",  # Simplified for now
            "CurrentOrder": json.dumps(order_details, indent=2),
            "PreviousOrders": json.dumps(
                self.oom.get_customer_orders(member_id) if member_id else [], indent=2
            ),
        }

        # Get and format prompt
        prompt = self.bedrock.get_prompt("feedback-q1-intro")
        formatted_prompt = prompt["variants"][0]["templateConfiguration"]["text"][
            "text"
        ]
        for key, value in context.items():
            formatted_prompt = formatted_prompt.replace(f"{{{key}}}", value)

        agent_response = self.bedrock.invoke(formatted_prompt, order_id)

        # Create feedback record
        feedback = {
            "feedback_id": order_id,
            "customer_id": member_id,
            "order_id": order_id,
            "order_time": order_details["createdAt"],
            "order_type": order_details["type"],
            "oom_location_id": oom_location_details["id"],
            "oom_location_name": oom_location_details["name"],
            "pos_location_id": order_details["posLocationId"],
            "organization": oom_location_details["organization"],
            "feedback_start": datetime.now().isoformat(),
            "start_question": agent_response["MSG"],
            "status": "started",
        }

        if order_details.get("consumer"):
            customer_name = order_details.get("consumer").get("name")
            feedback["customer_name"] = customer_name
        # Store feedback in dynamodb
        self.dynamodb.put_feedback(feedback)

        return {
            "session_id": order_id,
            "question": agent_response["MSG"],
            "options": agent_response["KEYWORDS"].split(","),
            "oom_location_name": oom_location_details["name"],
            "organization": feedback["organization"],
        }

    def process_chat(self, order_id: str, choices: List[str], flow: str) -> Dict:
        """Process chat interaction"""
        prompt_name = (
            "feedback-q2-positive" if flow == "positive" else "feedback-q3-negative"
        )
        saved_prompt = self.bedrock.get_prompt(prompt_name)
        formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"]["text"][
            "text"
        ]
        formatted_prompt = formatted_prompt.replace(
            "{SelectedOptions}", ",".join(choices)
        )

        agent_response = self.bedrock.invoke(formatted_prompt, order_id)
        update_feedback = {}
        previous_res = ", ".join(choices)
        if flow == "positive":
            update_feedback = {
                "start_responses": previous_res,
                "positive_question": agent_response["MSG"],
            }
        else:
            update_feedback = {
                "positive_responses": previous_res,
                "negative_question": agent_response["MSG"],
            }
        self.dynamodb.update_feedback(order_id, update_feedback)

        return {
            "session_id": order_id,
            "question": agent_response["MSG"],
            "options": agent_response["KEYWORDS"].split(","),
        }

    def suggest_reviews(self, order_id: str, choices: List[str]) -> Dict:
        """Generate review suggestions"""
        saved_prompt = self.bedrock.get_prompt("feedback-q4-review")
        formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"]["text"][
            "text"
        ]
        formatted_prompt = formatted_prompt.replace(
            "{SelectedOptions}", ",".join(choices)
        )

        agent_response = self.bedrock.invoke(formatted_prompt, order_id)
        update_data = {"negative_responses": ", ".join(choices)}
        self.dynamodb.update_feedback(order_id, update_data)

        return {"session_id": order_id, "review_choices": agent_response}

    def end_session(self, order_id: str, feedback_text: str) -> Dict:
        """End feedback session"""
        saved_prompt = self.bedrock.get_prompt("feedback-q5-summary")
        formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"]["text"][
            "text"
        ]
        formatted_prompt = formatted_prompt.replace("{UserReview}", feedback_text)

        agent_response = self.bedrock.invoke(formatted_prompt, order_id)

        update_data = {
            "summary": agent_response["SUMMARY"],
            "score": agent_response["SCORE"],
            "feedback_end": datetime.now().isoformat(),
            "status": "completed",
        }
        self.dynamodb.update_feedback(order_id, update_data)

        # End the session
        self.bedrock.invoke(
            "Thank you for your feedback. Session ending.", order_id, end_session=True
        )

        return {
            "session_id": order_id,
            "summary": agent_response["SUMMARY"],
            "score": agent_response["SCORE"],
        }

    def get_feedbacks(self, input: Dict[str, Any]) -> List[Dict]:
        """Get feedback list from DynamoDB"""
        location_id = input.get("location")
        organization = input.get("organization")
        startTime = input.get("startTime")
        endTime = input.get("endTime")
        current_app.logger.info(
            f"get_feedbacks location_id: {location_id}, organization: {organization}, startTime: {startTime}, endTime: {endTime}"
        )

        if location_id:
            return self.dynamodb.query_feedbacks_by_location(
                location_id, startTime, endTime
            )
        return self.dynamodb.query_feedbacks_by_organization(
            organization, startTime, endTime
        )

    def get_feedback_summary(
        self, location_id: str, start_date: str, end_date: str
    ) -> Dict:
        """Get feedback summary statistics"""
        feedbacks = self.get_feedbacks(location_id, start_date, end_date)

        stats = {
            "started": 0,
            "completed": 0,
            "avg_score": 0,
            "positive_words": [],
            "negative_words": [],
        }

        total_score = 0
        positive_responses = []
        negative_responses = []

        for doc in feedbacks:
            source = doc["_source"]
            if source.get("status") == "started":
                stats["started"] += 1
            elif source.get("status") == "completed":
                stats["completed"] += 1
                total_score += float(source.get("score", 0))

            positive_responses.extend(source.get("start_responses", []))
            positive_responses.extend(source.get("positive_responses", []))
            negative_responses.extend(source.get("negative_responses", []))

        if stats["completed"] > 0:
            stats["avg_score"] = total_score / stats["completed"]

        # Process word frequencies
        positive_counts = Counter(positive_responses)
        negative_counts = Counter(negative_responses)

        stats["positive_words"] = [
            {"text": word, "value": count} for word, count in positive_counts.items()
        ]
        stats["negative_words"] = [
            {"text": word, "value": count} for word, count in negative_counts.items()
        ]

        return stats
