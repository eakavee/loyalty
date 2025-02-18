from datetime import datetime
import traceback
from typing import Dict, List, Any, Optional
from services.bedrock import BedrockClient
from services.oom import OomClient
from services.dynamodb import DynamoDBClient
from flask import current_app

import json
from collections import Counter
import time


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

    def split_the_options(self, optionStr: str) -> List[str]:
        if isinstance(optionStr, list):
            return optionStr  # already a list
        options = optionStr.split(",")
        return [option.strip() for option in options]

    def get_history(self, data: List[Dict]) -> List[Dict]:
        history = []
        for item in data:
            if item.get("human") and item.get("ai"):
                history.append({"human": item["human"], "ai": item["ai"]})
        return history

    def start_session(self, order_id: str) -> Dict:
        """Start a new feedback session"""
        timings = {}
        start_total = time.perf_counter()

        try:
            # Get existing feedback
            start_get_feedback = time.perf_counter()
            existing_feedback = self.dynamodb.get_feedback(order_id)
            timings["get_feedback_dynamodb"] = round(
                (time.perf_counter() - start_get_feedback) * 1000, 2
            )

            if existing_feedback:
                return {
                    **existing_feedback,
                    "performance_metrics": {"durations_ms": timings},
                }

            # Get order details
            start_get_order = time.perf_counter()
            order_details = self.oom.get_order(order_id) or {}
            timings["get_oom_order"] = round(
                (time.perf_counter() - start_get_order) * 1000, 2
            )

            posLocationId = order_details.get("posLocationId")
            if not posLocationId:
                return {
                    "session_id": order_id,
                    "question": "Sorry, we are having a problem now, we couldn't find your order. please try again.",
                    "options": [],
                    "performance_metrics": {"durations_ms": timings},
                }

            # Get location details
            start_get_location = time.perf_counter()
            oom_location_details = self.oom.get_location(order_details["posLocationId"])
            timings["get_oom_location"] = round(
                (time.perf_counter() - start_get_location) * 1000, 2
            )

            # Get location settings
            start_get_settings = time.perf_counter()
            location_setting = self.dynamodb.get_setting_by_location(
                oom_location_details["id"]
            )
            timings["get_settings"] = round(
                (time.perf_counter() - start_get_settings) * 1000, 2
            )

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
                    "performance_metrics": {"durations_ms": timings},
                }

            # Process member info and context
            start_process_context = time.perf_counter()
            member_id = ""
            customer_name = ""
            if order_details.get("consumer"):
                member_id = order_details.get("consumer").get("id")
                customer_name = order_details.get("consumer").get("name")

            customer_name = (
                customer_name.strip().capitalize()
            )  # Trim whitespace from customer_name
            context = {
                "MenuData": "",
                "CurrentOrder": json.dumps(order_details, indent=2),
                "CustomerName": customer_name,
            }
            timings["process_context_include_get_previous_orders"] = round(
                (time.perf_counter() - start_process_context) * 1000, 2
            )

            # Get and invoke prompt
            start_bedrock = time.perf_counter()
            prompt = self.bedrock.get_prompt("feedback-q1-intro")
            formatted_prompt = prompt["variants"][0]["templateConfiguration"]["text"][
                "text"
            ]
            for key, value in context.items():
                formatted_prompt = formatted_prompt.replace(f"{{{key}}}", value)
            timings["bedrock_get_prompt"] = round(
                (time.perf_counter() - start_bedrock) * 1000, 2
            )

            invoke_bedrock = time.perf_counter()
            chat_history = []
            agent_response_text = self.bedrock.invoke_bedrock_model(
                chat_history, formatted_prompt
            )

            agent_response = json.loads(agent_response_text)

            timings["bedrock_processing"] = round(
                (time.perf_counter() - invoke_bedrock) * 1000, 2
            )

            # Prepare feedback data
            feedback = {
                "feedback_id": order_id,
                "customer_id": member_id,
                "order_id": order_id,
                "order_type": order_details["type"],
                "oom_location_id": oom_location_details["id"],
                "oom_location_name": oom_location_details["name"],
                "pos_location_id": order_details["posLocationId"],
                "organization": oom_location_details["organization"],
                "feedback_start": int(datetime.now().timestamp() * 1000),
                "status": "started",
                "customer_name": "Unknown Customer",
                "last_pending_step": "start",
                "data": [
                    {
                        "question": agent_response["MSG"],
                        "options": self.split_the_options(agent_response["KEYWORDS"]),
                        "step": "start",
                        "ai": agent_response_text,
                        "human": formatted_prompt,
                        "selections": [],
                    }
                ],
            }

            if order_details.get("consumer"):
                customer_name = order_details.get("consumer").get("name")
                feedback["customer_name"] = customer_name
            # Store feedback
            start_store = time.perf_counter()
            self.dynamodb.put_feedback(feedback)
            timings["update_feedback_dynamodb"] = round(
                (time.perf_counter() - start_store) * 1000, 2
            )

            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            feedback["performance_metrics"] = {"durations_ms": timings}
            feedback["formatted_prompt"] = formatted_prompt

            return self.dynamodb.remove_pattern_keys(feedback)

        except Exception as e:
            current_app.logger.error(traceback.format_exc())
            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            raise Exception(f"Start session failed: {str(e)}, durations: {timings}")

    def update_step_data(self, data: List[Dict], updated_item: Dict) -> List[Dict]:
        """Update step data by removing existing step and adding new one"""
        step = updated_item.get("step")
        if not step:
            return data

        # Remove existing step data
        data = [item for item in data if item["step"] != step]
        # Add new step data
        data.append(updated_item)

        return data

    def process_positive_chat(self, order_id: str, start_selections: List[str]) -> Dict:
        """Process positive chat interaction"""
        timings = {}
        start_total = time.perf_counter()

        try:
            # Get and format prompt
            start_get_prompt = time.perf_counter()
            saved_prompt = self.bedrock.get_prompt("feedback-q2-positive")
            formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"][
                "text"
            ]["text"]
            formatted_prompt = formatted_prompt.replace(
                "{SelectedOptions}", ",".join(start_selections)
            )
            timings["get_prompt"] = round(
                (time.perf_counter() - start_get_prompt) * 1000, 2
            )

            existing_feedback = self.dynamodb.get_feedback(order_id)
            data = existing_feedback.get("data", [])

            history = self.get_history(data)
            # Invoke agent
            start_invoke = time.perf_counter()
            agent_response_text = self.bedrock.invoke_bedrock_model(
                history, formatted_prompt
            )
            agent_response = json.loads(agent_response_text)
            timings["invoke_agent"] = round(
                (time.perf_counter() - start_invoke) * 1000, 2
            )

            for item in data:
                if item["step"] == "start":
                    item["selections"] = start_selections

            positive_step_data = {
                "question": agent_response["MSG"],
                "options": self.split_the_options(agent_response["KEYWORDS"]),
                "step": "positive_chat",
                "selections": [],
                "human": formatted_prompt,
                "ai": agent_response_text,
                "isStepIgnored": False,
            }

            updated_data = self.update_step_data(data, positive_step_data)
            updated_feedback = {
                **existing_feedback,
                "data": updated_data,
                "last_pending_step": "positive_chat",
            }

            start_store = time.perf_counter()
            self.dynamodb.put_feedback(updated_feedback)
            timings["store_feedback_dynamodb"] = round(
                (time.perf_counter() - start_store) * 1000, 2
            )

            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            updated_feedback["performance_metrics"] = {"durations_ms": timings}
            updated_feedback["formatted_prompt"] = formatted_prompt

            return self.dynamodb.remove_pattern_keys(updated_feedback)

        except Exception as e:
            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            raise Exception(
                f"Process positive chat failed: {str(e)}, durations: {timings}"
            )

    def process_negative_chat(
        self,
        order_id: str,
        positive_selections: List[str],
        ignorePositiveSelection: bool,
    ) -> Dict:
        """Process negative chat interaction"""
        timings = {}
        start_total = time.perf_counter()

        try:
            # Get existing feedback
            start_get = time.perf_counter()
            existing_feedback = self.dynamodb.get_feedback(order_id)
            data = existing_feedback.get("data", [])
            timings["get_feedback_dynamodb"] = round(
                (time.perf_counter() - start_get) * 1000, 2
            )

            if ignorePositiveSelection:
                positive_step_data = {
                    "question": "",
                    "options": [],
                    "step": "positive_chat",
                    "selections": [],
                    "isStepIgnored": True,
                }
                data = self.update_step_data(data, positive_step_data)
                for item in data:
                    if item["step"] == "start":
                        item["selections"] = []
            else:
                for item in data:
                    if item["step"] == "positive_chat":
                        item["selections"] = positive_selections

            history = self.get_history(data)

            # Get and process prompt
            start_prompt = time.perf_counter()
            saved_prompt = self.bedrock.get_prompt("feedback-q3-negative")
            formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"][
                "text"
            ]["text"]
            formatted_prompt = formatted_prompt.replace(
                "{SelectedOptions}", ",".join(positive_selections)
            )
            timings["bedrock_get_prompt"] = round(
                (time.perf_counter() - start_prompt) * 1000, 2
            )
            invoke_bedrock = time.perf_counter()
            agent_response_text = self.bedrock.invoke_bedrock_model(
                history, formatted_prompt
            )
            agent_response = json.loads(agent_response_text)
            timings["bedrock_process_invoke"] = round(
                (time.perf_counter() - invoke_bedrock) * 1000, 2
            )

            negative_step_data = {
                "question": agent_response["MSG"],
                "options": self.split_the_options(agent_response["KEYWORDS"]),
                "step": "negative_chat",
                "selections": [],
                "human": formatted_prompt,
                "ai": agent_response_text,
            }
            updated_data = self.update_step_data(data, negative_step_data)
            updated_feedback = {
                **existing_feedback,
                "data": updated_data,
                "last_pending_step": "negative_chat",
            }

            # Store feedback
            start_store = time.perf_counter()
            self.dynamodb.put_feedback(updated_feedback)
            timings["store_feedback_dynamodb"] = round(
                (time.perf_counter() - start_store) * 1000, 2
            )

            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            updated_feedback["performance_metrics"] = {"durations_ms": timings}
            updated_feedback["formatted_prompt"] = formatted_prompt

            return self.dynamodb.remove_pattern_keys(updated_feedback)

        except Exception as e:
            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            raise Exception(
                f"Process negative chat failed: {str(e)}, durations: {timings}"
            )

    def process_chat(
        self,
        order_id: str,
        choices: List[str],
        flow: str,
        ignorePositiveSelection: bool,
    ) -> Dict:
        """Process chat interaction based on flow type"""
        if flow == "positive":
            return self.process_positive_chat(order_id, start_selections=choices)
        else:
            return self.process_negative_chat(
                order_id,
                positive_selections=choices,
                ignorePositiveSelection=ignorePositiveSelection,
            )

    def suggest_reviews(self, order_id: str, negative_selections: List[str]) -> Dict:
        """Generate review suggestions"""
        timings = {}
        start_total = time.perf_counter()

        try:
            # Get and process prompt
            start_prompt = time.perf_counter()

            saved_prompt = self.bedrock.get_prompt("feedback-q4-review")
            formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"][
                "text"
            ]["text"]
            formatted_prompt = formatted_prompt.replace(
                "{SelectedOptions}", ",".join(negative_selections)
            )
            timings["get_prompt"] = round(
                (time.perf_counter() - start_prompt) * 1000, 2
            )

            existing_feedback = self.dynamodb.get_feedback(order_id)
            data = existing_feedback.get("data", [])
            for item in data:
                if item["step"] == "negative_chat":
                    item["selections"] = negative_selections
                    break

            history = self.get_history(data)
            # Invoke agent
            start_invoke = time.perf_counter()
            agent_response_text = self.bedrock.invoke_bedrock_model(
                history, formatted_prompt
            )
            agent_response = json.loads(agent_response_text)
            timings["bedrock_invoke_agent"] = round(
                (time.perf_counter() - start_invoke) * 1000, 2
            )

            updated_feedback = {
                **existing_feedback,
                "data": data,
                "last_pending_step": "review",
                "review_choices": agent_response,
                "review_human": formatted_prompt,
            }

            # Store feedback
            start_store = time.perf_counter()
            self.dynamodb.put_feedback(updated_feedback)
            timings["store_feedback_dynamodb"] = round(
                (time.perf_counter() - start_store) * 1000, 2
            )

            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            updated_feedback["performance_metrics"] = {"durations_ms": timings}
            updated_feedback["formatted_prompt"] = formatted_prompt

            return self.dynamodb.remove_pattern_keys(updated_feedback)

        except Exception as e:
            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            raise Exception(f"Suggest reviews failed: {str(e)}, durations: {timings}")

    def end_session(self, order_id: str, feedback_text: str) -> Dict:
        """End feedback session"""
        timings = {}
        start_total = time.perf_counter()

        try:
            # Get and process prompt
            start_prompt = time.perf_counter()
            saved_prompt = self.bedrock.get_prompt("feedback-q5-summary")
            formatted_prompt = saved_prompt["variants"][0]["templateConfiguration"][
                "text"
            ]["text"]
            formatted_prompt = formatted_prompt.replace("{UserReview}", feedback_text)
            timings["get_prompt"] = round(
                (time.perf_counter() - start_prompt) * 1000, 2
            )

            existing_feedback = self.dynamodb.get_feedback(order_id)
            data = existing_feedback.get("data", [])
            history = self.get_history(data)
            # Invoke agent
            start_invoke = time.perf_counter()
            agent_response_text = self.bedrock.invoke_bedrock_model(
                history, formatted_prompt
            )
            agent_response = json.loads(agent_response_text)
            timings["invoke_agent"] = round(
                (time.perf_counter() - start_invoke) * 1000, 2
            )

            # Update feedback
            start_update = time.perf_counter()
            update_data = {
                "feedback_text": feedback_text,
                "summary": agent_response["SUMMARY"],
                "score": agent_response["SCORE"],
                "feedback_end": datetime.now().isoformat(),
                "last_pending_step": "completed",
                "status": "completed",
            }
            updated_feedback = self.dynamodb.update_feedback(order_id, update_data)
            timings["update_feedback"] = round(
                (time.perf_counter() - start_update) * 1000, 2
            )

            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            updated_feedback["performance_metrics"] = {"durations_ms": timings}
            updated_feedback["formatted_prompt"] = formatted_prompt

            return self.dynamodb.remove_pattern_keys(updated_feedback)

        except Exception as e:
            timings["total_duration"] = round(
                (time.perf_counter() - start_total) * 1000, 2
            )
            raise Exception(f"End session failed: {str(e)}, durations: {timings}")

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
            positive_responses.extend(start_res)
            feedback_data = feedback.get("data", [])
            for item in feedback_data:
                if item["step"] == "positive_chat" or item["step"] == "start":
                    positive_responses.extend(item["selections"])
                if item["step"] == "negative_chat":
                    negative_responses.extend(item["selections"])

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
