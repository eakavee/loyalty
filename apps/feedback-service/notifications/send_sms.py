import os
from twilio.rest import Client
from typing import TypedDict, Optional
from dataclasses import dataclass
import json
import logging
from typing import Dict, Any


logger = logging.getLogger(__name__)


@dataclass
class SmsEvent:
    """SMS event data structure"""

    to: str
    message: str


def prepare_sms_message(actionData: Dict[str, Any]) -> str:
    review_app_url = os.getenv(
        "FEEDBACK_REVIEW_APP_URL", "https://feedback.oolio.dev/order"
    )
    order_id = actionData.get("orderId")
    feedback_url = f"{review_app_url}/{order_id}"
    store_name = actionData.get("locationName")
    customer_name = actionData.get("customerName")
    message = f"Thanks for visiting {store_name}, {customer_name}! We'd love your feedback—tell us about your experience here: {feedback_url}"

    return message


def send_feedback_sms(actionData: Dict) -> bool:
    try:
        phone = actionData.get("phone")
        message = prepare_sms_message(actionData)

        if not phone:
            return False

        # Get Twilio credentials
        account_sid = os.getenv("TWILIO_ACCOUNT_SID")
        if not account_sid:
            raise ValueError("Twilio SID not provided")

        auth_token = os.getenv("TWILIO_AUTH_TOKEN")
        if not auth_token:
            raise ValueError("Twilio token not provided")

        messaging_service_sid = os.getenv("TWILIO_MESSAGING_SERVICE_SID")
        if not messaging_service_sid:
            raise ValueError("Twilio messaging service ID not provided")

        # Initialize Twilio client
        client = Client(account_sid, auth_token)

        logger.info(f"Initialized Twilio client: {bool(client)}")

        # Send message
        response = client.messages.create(
            messaging_service_sid=messaging_service_sid,
            to=phone,
            body=message,
            from_="Oolio",
        )

        success = bool(response.sid)
        logger.info(
            f"SMS sending {'successful' if success else 'failed'}: {response.sid}"
        )
        return success

    except Exception as e:
        logger.error(f"Error delivering SMS: {str(e)}")
        return False
