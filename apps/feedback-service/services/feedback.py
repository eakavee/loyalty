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
        current_app.logger.info(f"order_details: {order_details}")
        posLocationId = order_details.get("posLocationId")
        if not posLocationId:
            return {
                "session_id": order_id,
                "question": "Sorry, we are having a problem now, we couldn't find your order. please try again.",
                "options": [],
                "isFeedbackGiven": False,
            }
        oom_location_details = self.oom.get_location(order_details["posLocationId"])

        oom_location_id = oom_location_details["id"]

        location_setting = self.dynamodb.get_setting_by_location(oom_location_id)
        location_enabled = (
            location_setting.get("enabled", False) if location_setting else False
        )
        if not location_enabled:
            return {
                "session_id": order_id,
                "question": "Feedback is not enabled for this location",
                "options": [],
                "isFeedbackGiven": False,
                "locationEnabled": False,
            }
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
            "customer_name": "Unknown Customer",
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
            "locationEnabled": True,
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
        status = input.get("status") or "completed"
        current_app.logger.info(
            f"get_feedbacks location_id: {location_id}, organization: {organization}, startTime: {startTime}, endTime: {endTime}"
        )

        if location_id:
            return self.dynamodb.query_feedbacks_by_location(
                location_id, startTime, endTime, status
            )
        return self.dynamodb.get_feedbacks_by_org(
            organization, startTime, endTime, status
        )

    def filter_feedbacks_by_order_type(
        self, feedbacks: List[Dict], order_type: str
    ) -> List[Dict]:
        """Filter feedbacks by order type"""
        return [
            feedback
            for feedback in feedbacks
            if feedback.get("order_type") == order_type
        ]

    def get_feedback_summaries(self, input: Dict[str, Any]) -> Dict:
        """Get feedback summary statistics"""
        completed_feedbacks = self.get_feedbacks(input)

        input["status"] = "started"
        started_feedbacks = self.get_feedbacks(input)

        order_type = input.get("orderType")
        if order_type:
            completed_feedbacks = self.filter_feedbacks_by_order_type(
                completed_feedbacks, order_type
            )
            started_feedbacks = self.filter_feedbacks_by_order_type(
                started_feedbacks, order_type
            )

        stats = {
            "started": len(started_feedbacks),
            "completed": 0,
            "avg_score": 0,
            "positive_words": [],
            "negative_words": [],
        }

        total_score = 0
        positive_responses = []
        negative_responses = []

        for feedback in completed_feedbacks:
            stats["started"] += 1
            stats["completed"] += 1
            total_score += float(feedback.get("score", 0))
            start_res = feedback.get("start_responses", "").split(", ")
            positive_res = feedback.get("positive_responses", "").split(", ")
            negative_res = feedback.get("negative_responses", "").split(", ")
            positive_responses.extend(start_res)
            positive_responses.extend(positive_res)
            negative_responses.extend(negative_res)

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
